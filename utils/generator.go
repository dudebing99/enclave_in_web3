package utils

import (
	"crypto/md5"
	"fmt"

	"github.com/google/uuid"
)

func GenerateRequestId() string {
	uuid := uuid.NewString()
	md5Bytes := md5.Sum([]byte(uuid))
	md5Str := fmt.Sprintf("%x", md5Bytes)
	return md5Str[0:15]
}
