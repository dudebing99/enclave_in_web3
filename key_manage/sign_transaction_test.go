package key_manage

import (
	"fmt"
	"math/big"
	"testing"
)

func TestDecodeRLPTransaction(t *testing.T) {
	rlpRawTx := "a202e0610101010194cb75c706a45feff971359f53df7dd6df47a410130180c0808080"

	tx, err := DecodeRLPRawTransaction(rlpRawTx)
	if err != nil {
		t.Fatal(err)
	} else {
		txJson, _ := tx.MarshalJSON()
		fmt.Println(string(txJson))
	}

	keyBytes := "aead75071f4a9437df36d08acdcbb78b8dca55d02f0631f33f72274e9ee45a98"
	signedRawTxStr, err := SignTransaction(rlpRawTx, big.NewInt(97), keyBytes)
	fmt.Println(signedRawTxStr)

	tx, err = DecodeRLPRawTransaction(signedRawTxStr)
	if err != nil {
		t.Fatal(err)
	} else {
		txJson, _ := tx.MarshalJSON()
		fmt.Println(string(txJson))
	}
}

func TestDecodeTransaction(t *testing.T) {
	rawTx := "02e0610101010194cb75c706a45feff971359f53df7dd6df47a410130180c0808080"
	//02 e0 0101010101 94 cb75c706a45feff971359f53df7dd6df47a41013 0180c0 808080 	-- Go
	//02 dd 0101010101 94 cb75c706a45feff971359f53df7dd6df47a41013 0180c0			-- Java
	tx, err := DecodeRawTransaction(rawTx)
	if err != nil {
		t.Fatal(err)
	} else {
		txJson, err := tx.MarshalJSON()
		if err != nil {
			t.Fatal(err)
		}
		fmt.Println(string(txJson))
	}

	keyBytes := "aead75071f4a9437df36d08acdcbb78b8dca55d02f0631f33f72274e9ee45a98"
	signedRawTxStr, err := SignTransaction2(rawTx, big.NewInt(97), keyBytes)
	if err != nil {
		t.Fatal(err)
	}

	tx, err = DecodeRawTransaction(signedRawTxStr)
	if err != nil {
		t.Fatal(err)
	} else {
		txJson, _ := tx.MarshalJSON()
		fmt.Println(string(txJson))
	}
}
