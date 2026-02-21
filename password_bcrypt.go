package vobj

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

// passwordBCrypt é um Value Object que gerencia o hash de senhas com algoritmo bcrypt.
type bcryptPassword struct {
	hash string
}

// NewBcrypt cria um novo Value Object Password a partir de uma senha em texto plano.
// Ele gera o hash automaticamente.
func NewBcrypt(plainText string) (bcryptPassword, error) {
	if len(plainText) == 0 {
		return bcryptPassword{}, errors.New("senha está vazia")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(plainText), bcrypt.DefaultCost)
	if err != nil {
		return bcryptPassword{}, err
	}
	return bcryptPassword{hash: string(hashed)}, nil
}

// RestoreBcrypt cria um Value Object Password a partir de um hash já existente (do banco de dados).
// Não há validação aqui, pois confiamos que o hash no banco é válido.
func RestoreBcrypt(existingHash string) (bcryptPassword, error) {
	if len(existingHash) == 0 {
		return bcryptPassword{}, errors.New("hash está vazio")
	}
	return bcryptPassword{hash: existingHash}, nil
}

// Compare compara a senha em texto plano com o hash armazenado.
func (p bcryptPassword) Compare(plainText string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(p.hash), []byte(plainText))
	return err == nil
}

// String retorna o valor do hash.
func (p bcryptPassword) String() string {
	return p.hash
}
