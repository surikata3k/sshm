package keys

import (
	"crypto/ecdsa"
	"crypto/rsa"

	"golang.org/x/crypto/ssh"
)

func bitsOf(cp ssh.CryptoPublicKey) int {
	switch k := cp.CryptoPublicKey().(type) {
	case *rsa.PublicKey:
		return k.N.BitLen()
	case *ecdsa.PublicKey:
		return k.Curve.Params().BitSize
	}
	return 256 // ed25519 and others
}
