package dns

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
)

var ErrInvalidIP = errors.New("invalid dns server ip")
var ErrAlreadyExists = errors.New("dns server already exists")
var ErrNotFound = errors.New("dns server not found")

type Manager struct {
	path string
	mu   sync.Mutex
}

func NewManager(path string) *Manager { return &Manager{path: path} }

func (m *Manager) List() ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.readLocked()
}

func (m *Manager) Add(server string) error {
	if !isValidIPv4(server) {
		return ErrInvalidIP
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	servers, err := m.readLocked()
	if err != nil {
		return err
	}
	for _, s := range servers {
		if s == server {
			return ErrAlreadyExists
		}
	}
	servers = append(servers, server)
	return m.writeLocked(servers)
}

func (m *Manager) Delete(server string) error {
	if !isValidIPv4(server) {
		return ErrInvalidIP
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	servers, err := m.readLocked()
	if err != nil {
		return err
	}
	out := make([]string, 0, len(servers))
	found := false
	for _, s := range servers {
		if s == server {
			found = true
			continue
		}
		out = append(out, s)
	}
	if !found {
		return ErrNotFound
	}
	return m.writeLocked(out)
}

func (m *Manager) readLocked() ([]string, error) {
	f, err := os.Open(m.path)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("open resolv.conf: %w", err)
	}
	defer f.Close()

	var servers []string
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if strings.HasPrefix(line, "nameserver ") {
			fields := strings.Fields(line)
			if len(fields) == 2 && isValidIPv4(fields[1]) {
				servers = append(servers, fields[1])
			}
		}
	}
	if err := s.Err(); err != nil {
		return nil, fmt.Errorf("read resolv.conf: %w", err)
	}
	return servers, nil
}

func (m *Manager) writeLocked(servers []string) error {
	var b strings.Builder
	for _, s := range servers {
		b.WriteString("nameserver ")
		b.WriteString(s)
		b.WriteByte('\n')
	}
	if err := os.WriteFile(m.path, []byte(b.String()), 0o644); err != nil {
		return fmt.Errorf("write resolv.conf: %w", err)
	}
	return nil
}

func isValidIPv4(ip string) bool {
	parts := strings.Split(ip, ".")
	if len(parts) != 4 {
		return false
	}
	for _, p := range parts {
		if p == "" {
			return false
		}
		if len(p) > 1 && p[0] == '0' {
			return false
		}
		n := 0
		for _, ch := range p {
			if ch < '0' || ch > '9' {
				return false
			}
			n = n*10 + int(ch-'0')
		}
		if n > 255 {
			return false
		}
	}
	return true
}
