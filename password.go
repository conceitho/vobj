package vobj

type Password interface {
	Compare(plainText string) bool
	String() string
}
