package vobj_test

import (
	"crypto/md5"
	"encoding/hex"
	"testing"

	"github.com/conceitho/vobj"
	"github.com/stretchr/testify/assert"
)

func TestNewMD5(t *testing.T) {
	pass, err := vobj.NewMD5("password")
	assert.Nil(t, err, "Erro ao criar senha a partir de texto plano")
	assert.NotNil(t, pass, "Erro ao criar senha a partir de texto plano")
	isEqual := pass.Compare("password")
	assert.True(t, isEqual, "Senha não corresponde ao texto plano")
}

func TestRestoreMD5(t *testing.T) {
	hasher := md5.New()
	hasher.Write([]byte("password"))
	hash := hex.EncodeToString(hasher.Sum(nil))

	assert.NotNil(t, hash)
	pass, err := vobj.RestoreMD5(hash)
	assert.Nil(t, err)
	assert.NotNil(t, pass, "Erro ao criar senha a partir de hash")
	isEqual := pass.Compare("password")
	assert.True(t, isEqual, "Senha não corresponde ao texto plano")
}

func TestNewMD5_WhenPasswordIsEmpty(t *testing.T) {
	pass, err := vobj.NewMD5("")
	assert.NotNil(t, err)
	assert.Empty(t, pass)
	assert.Equal(t, "senha está vazia", err.Error())
}

func TestRestoreMD5_WhenHashIsEmpty(t *testing.T) {
	pass, err := vobj.RestoreMD5("")
	assert.NotNil(t, err)
	assert.Empty(t, pass)
	assert.Equal(t, "hash está vazio", err.Error())
}
