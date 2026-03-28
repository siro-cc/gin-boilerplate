package services

import "golang.org/x/crypto/bcrypt"

// BcryptPasswordHasher hashes and compares passwords with bcrypt.
type BcryptPasswordHasher struct{}

// Hash hashes a plain text password.
func (BcryptPasswordHasher) Hash(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hashedPassword), nil
}

// Compare checks whether a hashed password matches the plain text password.
func (BcryptPasswordHasher) Compare(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}
