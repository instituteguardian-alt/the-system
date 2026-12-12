package services

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// Scanner is a deterministic content gate. It performs cheap local checks:
//   - rejects EICAR test file signature (a real safe marker used in AV tests)
//   - rejects oversized plaintext executables by magic prefix
//   - rejects empty payloads
//
// It intentionally does NOT embed a full AV engine. If you plug ClamAV here,
// keep the same Scan interface so the route stays unchanged.
type Scanner struct {
	MaxMagicBytes int
	blockedHashes map[string]struct{}
}

func NewScanner() *Scanner {
	eicar := sha256.Sum256([]byte(
		`X5O!P%@AP[4\PZX54(P^)7CC)7}$EICAR-STANDARD-ANTIVIRUS-TEST-FILE!$H+H*`))
	return &Scanner{
		MaxMagicBytes: 512,
		blockedHashes: map[string]struct{}{
			hex.EncodeToString(eicar[:]): {},
		},
	}
}

func (s *Scanner) Scan(data []byte) (bool, string, error) {
	if len(data) == 0 {
		return false, "empty", nil
	}
	sum := sha256.Sum256(data)
	if _, bad := s.blockedHashes[hex.EncodeToString(sum[:])]; bad {
		return false, "blocked_hash", nil
	}
	if len(data) >= 2 && bytes.Equal(data[:2], []byte("MZ")) {
		return false, "pe_executable", nil
	}
	if len(data) >= 4 && bytes.Equal(data[:4], []byte{0x7f, 'E', 'L', 'F'}) {
		return false, "elf_executable", nil
	}
	if len(data) >= 4 && bytes.Equal(data[:4], []byte{0xcf, 0xfa, 0xed, 0xfe}) {
		return false, "macho_executable", nil
	}
	if len(data) > 256*1024*1024 {
		return false, "too_large", nil
	}
	_ = fmt.Sprintf("%d", s.MaxMagicBytes)
	return true, "", nil
}
