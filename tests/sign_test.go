//go:build exclude

package tests

import (
	"context"
	"crypto/ecdsa"
	"enclave_in_web3/chains"
	"encoding/hex"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"math/big"
	"testing"
)

func TestSign(t *testing.T) {
	client, err := ethclient.Dial("http://127.0.0.1:8545")

	keyBytes := "dfd5b91a521e985eef6d2b46cd0b170f72b0315c741b1e7389e1e4493c9e4f6f" // 0xE7c441409A79E8Eec7489de81697b3fE44281182
	privateKey, err := crypto.HexToECDSA(keyBytes)
	if err != nil {
		t.Fatal(err)
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		t.Fatal("error casting public key to ECDSA")
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

	balance, _ := client.BalanceAt(context.Background(), fromAddress, nil)
	t.Log("account:", fromAddress, ", balance:", balance)

	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("nonce", nonce)

	tip, _ := client.SuggestGasTipCap(context.Background())
	t.Log("tip", tip)

	// gasPrice = min(maxFeePerGas, baseFee + maxPriorityFeePerGas)
	value := big.NewInt(1)    // in wei
	gasLimit := uint64(30000) // in units
	//tip := big.NewInt(1000000000)    // maxPriorityFeePerGas = 1 Gwei
	feeCap := big.NewInt(2000000000) // maxFeePerGas = 2 Gwei
	if err != nil {
		t.Fatal(err)
	}

	toAddress := common.HexToAddress("0x9ECaAf6f3bc5cFAf596Ff8317e2cCd688Ca40Bd7")
	var data = []byte("666")

	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	tx := types.NewTx(&types.DynamicFeeTx{
		ChainID:   chainID,
		Nonce:     nonce,
		GasFeeCap: feeCap,
		GasTipCap: tip,
		Gas:       gasLimit,
		To:        &toAddress,
		Value:     value,
		Data:      data,
	})

	//signedTx, err := types.SignTx(tx, types.LatestSignerForChainID(chainID), privateKey)
	//
	//if err != nil {
	//	t.Fatal(err)
	//}

	//hash := tx.Hash()
	//t.Log("hash:", hash.Hex())

	signer := types.NewLondonSigner(chainID)
	signHash := signer.Hash(tx)
	t.Log("signHash:", signHash.Hex())

	privateKeyBytes, err := hex.DecodeString(keyBytes)
	if err != nil {
		t.Fatal(err)
	}
	signatureBytes, err := chains.Sign(chains.Ethereum, privateKeyBytes, signHash.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	signature := hex.EncodeToString(signatureBytes)
	t.Log("signature:", signature)

	signedTx, err := tx.WithSignature(signer, signatureBytes)
	if err != nil {
		t.Fatal(err)
	}

	err = client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		t.Fatal(err)
	}

	hash := signedTx.Hash()
	t.Log("txid:", hash.Hex())
}
