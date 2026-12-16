package service

import (
	"crypto/rand"
	"errors"
	"fmt"
)

// Kind letters start every id the server assigns (agni issue 2429), so a bare id read in a ticket or
// a log says what it names. Ids a client gave, and ids from before, carry no such letter.
const (
	ProjectKind byte = 'p'
	SeriesKind  byte = 's'
	DesignKind  byte = 'd'
)

// idAlphabet is base32's lowercase letters and digits. It has no '.', '_' or '-', so an assigned id
// matches newIDPattern, and no 0, 1, 8 or 9, so it reads aloud without ambiguity.
const idAlphabet = "abcdefghijklmnopqrstuvwxyz234567"

// assignAttempts is how often CreateWithID draws a fresh id after the one before was taken. A taken
// id is about one in 34 billion per record held, so a second draw is already rare.
const assignAttempts = 8

// NewID returns a fresh id of kind, the kind's letter and seven random characters, such as
// "p7k2qdwx".
func NewID(kind byte) string {
	b := make([]byte, 8)
	b[0] = kind
	r := make([]byte, 7)
	if _, err := rand.Read(r); err != nil {
		panic(fmt.Sprintf("crypto/rand: %v", err)) // rand.Read never fails on a supported platform
	}
	for i, v := range r {
		b[i+1] = idAlphabet[int(v)%len(idAlphabet)]
	}
	return string(b)
}

// CreateWithID runs create with given, or with a fresh id of kind when given is empty, and returns
// the id it created. A given id that create finds taken comes back as create's ErrAlreadyExists,
// since the caller chose it. A fresh id that is taken is drawn again, up to assignAttempts times.
func CreateWithID(given string, kind byte, create func(id string) error) (string, error) {
	if given != "" {
		return given, create(given)
	}
	var err error
	for range assignAttempts {
		id := NewID(kind)
		if err = create(id); !errors.Is(err, ErrAlreadyExists) {
			return id, err
		}
	}
	return "", fmt.Errorf("no free id after %d attempts: %w", assignAttempts, err)
}
