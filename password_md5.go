package vobj

import (
	"crypto/md5"
	"crypto/subtle"
	"encoding/hex"
	"errors"
)

// passwordMD5 é um Value Object que gerencia o hash de senhas com algoritmo MD5.
type mD5Password struct {
	hash string
}

// NewMD5 cria um novo Value Object Password a partir de uma senha em texto plano.
// Ele gera o hash automaticamente.
func NewMD5(plainText string) (mD5Password, error) {
	if len(plainText) == 0 {
		return mD5Password{}, errors.New("senha está vazia")
	}

	hasher := md5.New()
	hasher.Write([]byte(plainText))
	hashStr := hex.EncodeToString(hasher.Sum(nil))
	return mD5Password{hash: hashStr}, nil
}

// RestoreMD5Password cria um Value Object Password a partir de um hash já existente (do banco de dados).
// Não há validação aqui, pois confiamos que o hash no banco é válido.
func RestoreMD5(existingHash string) (mD5Password, error) {
	if len(existingHash) == 0 {
		return mD5Password{}, errors.New("hash está vazio")
	}
	return mD5Password{hash: existingHash}, nil
}

// Compare compara a senha em texto plano com o hash armazenado.
func (m mD5Password) Compare(plainText string) bool {
	hasher := md5.New()
	hasher.Write([]byte(plainText))
	plainHashStr := hex.EncodeToString(hasher.Sum(nil))

	// IMPORTANTE: ConstantTimeCompare evita ataques de tempo (timing attacks).
	return subtle.ConstantTimeCompare([]byte(m.hash), []byte(plainHashStr)) == 1
}

// String retorna o valor do hash.
func (m mD5Password) String() string {
	return m.hash
}
