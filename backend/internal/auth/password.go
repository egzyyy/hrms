package auth

import "golang.org/x/crypto/bcrypt"

// HashPassword turns a plain-text password into a bcrypt hash for storage. We
// never store the real password — only this one-way hash — so that a database
// leak does not expose users' passwords. bcrypt is deliberately slow, which
// makes brute-force guessing expensive, and it embeds a random "salt" so two
// users with the same password get different hashes.
func HashPassword(plain string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	return string(b), err
}

// CheckPassword reports whether plain matches the stored hash. It re-hashes the
// attempt and compares; a nil error from bcrypt means "match". Comparing hashes
// (never plain text) is what keeps the real password out of memory and logs.
func CheckPassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}
