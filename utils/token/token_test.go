package utils

import (
	"github.com/dgrijalva/jwt-go"
	"go-demo/utils/seq"
	"testing"
	"time"
)

func TestToken(t *testing.T) {
	claims := make(jwt.MapClaims)
	// 有效期
	claims[TokenClaimEXP] = time.Now().Add(time.Hour * time.Duration(1)).Unix()
	claims[TokenClaimUID] = seq.UUID()

	token, err := GenJwtToken(claims)
	if err != nil {
		t.Fatal(err)
	}

	t.Log("token:", token)

	isToken := CheckJwtToken(token)
	t.Log("isToken:", isToken)
	if !isToken {
		t.Fatal("未过期的 token 应该校验通过")
	}

	if uid, found := GetUIDFromToken(token); found {
		t.Log("用户id：", uid)
	}
}

func TestExpiredToken(t *testing.T) {
	claims := jwt.MapClaims{
		TokenClaimEXP: time.Now().Add(-time.Hour).Unix(),
	}
	token, err := GenJwtToken(claims)
	if err != nil {
		t.Fatal(err)
	}
	if CheckJwtToken(token) {
		t.Fatal("已过期的 token 不应通过校验")
	}
}

func TestRejectNoneAlgorithm(t *testing.T) {
	token := jwt.New(jwt.SigningMethodNone)
	signed, err := token.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseJwtToken(signed); err == nil {
		t.Fatal("使用 none 算法的 token 应被拒绝")
	}
}
