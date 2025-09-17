package device

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"github.com/sirupsen/logrus"

	"device-maintenance-server/internal/domain"
	"device-maintenance-server/internal/pkg/errors"
)

type TelnetConnection struct {
	conn     net.Conn
	timeout  time.Duration
	buffer   []byte
	logger   *logrus.Logger
}

type SSHConnection struct {
	// SSH connection implementation
	// This would use a library like golang.org/x/crypto/ssh
	conn     net.Conn
	timeout  time.Duration
	logger   *logrus.Logger
}

type ConnectionPool struct {
	connections map[string]interface{} // Can be *TelnetConnection or *SSHConnection
	mu          sync.RWMutex
	logger      *logrus.Logger
	crypto      *CryptoService
}

type CryptoService struct {
	key []byte
}

func NewConnectionPool(logger *logrus.Logger) *ConnectionPool {
	return &ConnectionPool{
		connections: make(map[string]interface{}),
		logger:      logger,
		crypto:      NewCryptoService(),
	}
}

func (p *ConnectionPool) GetConnection(ctx context.Context, deviceID string) (interface{}, error) {
	p.mu.RLock()
	conn, exists := p.connections[deviceID]
	p.mu.RUnlock()

	if !exists {
		return nil, errors.ErrDeviceNotFound
	}

	return conn, nil
}

func (p *ConnectionPool) CreateConnection(ctx context.Context, config *domain.ConnectRequest) (*DeviceConnection, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Check if connection already exists
	if _, exists := p.connections[config.IP]; exists {
		return nil, errors.New("connection already exists")
	}

	var conn interface{}
	var err error

	switch config.ConnectionType {
	case "telnet":
		conn, err = p.createTelnetConnection(config)
	case "ssh":
		conn, err = p.createSSHConnection(config)
	default:
		return nil, errors.ErrBadRequest
	}

	if err != nil {
		return nil, errors.Wrap(err, "failed to create connection")
	}

	p.connections[config.IP] = conn

	deviceConn := &DeviceConnection{
		ID:       config.IP,
		DeviceID: config.IP,
		Type:     config.ConnectionType,
		Host:     config.IP,
		Port:     config.getPort(),
		Username: config.Username,
		Password: config.Password, // This should be encrypted
		IsActive: true,
		LastUsed: time.Now(),
	}

	return deviceConn, nil
}

func (p *ConnectionPool) createTelnetConnection(config *domain.ConnectRequest) (*TelnetConnection, error) {
	address := fmt.Sprintf("%s:%d", config.IP, config.getPort())

	conn, err := net.DialTimeout("tcp", address, time.Duration(config.Timeout)*time.Second)
	if err != nil {
		return nil, errors.Wrap(err, "failed to connect to telnet server")
	}

	telnetConn := &TelnetConnection{
		conn:    conn,
		timeout: time.Duration(config.Timeout) * time.Second,
		buffer:  make([]byte, 4096),
		logger:  p.logger,
	}

	// Simple telnet negotiation (very basic)
	if err := telnetConn.negotiate(); err != nil {
		conn.Close()
		return nil, errors.Wrap(err, "telnet negotiation failed")
	}

	return telnetConn, nil
}

func (p *ConnectionPool) createSSHConnection(config *domain.ConnectRequest) (*SSHConnection, error) {
	// SSH implementation would go here
	// This is a placeholder - you'd use golang.org/x/crypto/ssh
	address := fmt.Sprintf("%s:%d", config.IP, config.getPort())

	conn, err := net.DialTimeout("tcp", address, time.Duration(config.Timeout)*time.Second)
	if err != nil {
		return nil, errors.Wrap(err, "failed to connect to SSH server")
	}

	sshConn := &SSHConnection{
		conn:    conn,
		timeout: time.Duration(config.Timeout) * time.Second,
		logger:  p.logger,
	}

	return sshConn, nil
}

func (p *ConnectionPool) ExecuteCommand(ctx context.Context, conn interface{}, command string, timeout int) (*CommandResult, error) {
	switch c := conn.(type) {
	case *TelnetConnection:
		return c.ExecuteCommand(command, timeout)
	case *SSHConnection:
		return c.ExecuteCommand(command, timeout)
	default:
		return nil, errors.ErrBadRequest
	}
}

func (p *ConnectionPool) CloseConnection(ctx context.Context, deviceID string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	conn, exists := p.connections[deviceID]
	if !exists {
		return nil
	}

	switch c := conn.(type) {
	case *TelnetConnection:
		c.Close()
	case *SSHConnection:
		c.Close()
	}

	delete(p.connections, deviceID)
	return nil
}

func (t *TelnetConnection) negotiate() error {
	// Very basic telnet negotiation
	// In a real implementation, you'd handle IAC commands properly
	return nil
}

func (t *TelnetConnection) ExecuteCommand(command string, timeout int) (*CommandResult, error) {
	start := time.Now()

	// Set deadline
	if err := t.conn.SetDeadline(time.Now().Add(time.Duration(timeout) * time.Second)); err != nil {
		return nil, errors.Wrap(err, "failed to set deadline")
	}

	// Send command
	if _, err := t.conn.Write([]byte(command + "\r\n")); err != nil {
		return nil, errors.Wrap(err, "failed to send command")
	}

	// Read response
	var output []byte
	buffer := make([]byte, 4096)

	for {
		n, err := t.conn.Read(buffer)
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, errors.Wrap(err, "failed to read response")
		}

		output = append(output, buffer[:n]...)

		// Simple heuristic to detect command completion
		// In a real implementation, you'd need proper prompt detection
		if len(output) > 0 && output[len(output)-1] == '\n' {
			break
		}
	}

	duration := time.Since(start)

	return &CommandResult{
		Output:    string(output),
		ExitCode:  0, // Would need to parse actual exit code
		Duration:  duration,
		Timestamp: time.Now(),
	}, nil
}

func (t *TelnetConnection) Close() {
	if t.conn != nil {
		t.conn.Close()
	}
}

func (s *SSHConnection) ExecuteCommand(command string, timeout int) (*CommandResult, error) {
	// SSH command execution implementation
	// This is a placeholder - you'd implement proper SSH session handling
	start := time.Now()

	// Simulate command execution
	time.Sleep(time.Millisecond * 100)

	duration := time.Since(start)

	return &CommandResult{
		Output:    "SSH command output (placeholder)",
		ExitCode:  0,
		Duration:  duration,
		Timestamp: time.Now(),
	}, nil
}

func (s *SSHConnection) Close() {
	if s.conn != nil {
		s.conn.Close()
	}
}

func NewCryptoService() *CryptoService {
	// Use the key from the architecture document
	key := "11111111111111111111111111111111"
	return &CryptoService{
		key: []byte(key),
	}
}

func (c *CryptoService) Encrypt(plaintext string) (string, error) {
	block, err := aes.NewCipher(c.key)
	if err != nil {
		return "", err
	}

	// Use ECB mode as specified in the architecture
	mode := NewECBEncrypter(block)
	paddedText := pkcs7Pad([]byte(plaintext), block.BlockSize())
	ciphertext := make([]byte, len(paddedText))
	mode.CryptBlocks(ciphertext, paddedText)

	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func (c *CryptoService) Decrypt(ciphertext string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(c.key)
	if err != nil {
		return "", err
	}

	mode := NewECBDecrypter(block)
	plaintext := make([]byte, len(data))
	mode.CryptBlocks(plaintext, data)

	// Remove PKCS7 padding
	plaintext, err = pkcs7Unpad(plaintext, block.BlockSize())
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

// PKCS7 padding helpers
func pkcs7Pad(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padText := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(data, padText...)
}

func pkcs7Unpad(data []byte, blockSize int) ([]byte, error) {
	if len(data)%blockSize != 0 {
		return nil, fmt.Errorf("data is not padded")
	}

	padding := int(data[len(data)-1])
	if padding < 1 || padding > blockSize {
		return nil, fmt.Errorf("invalid padding")
	}

	return data[:len(data)-padding], nil
}

// ECB mode implementations (not recommended for production, but as per architecture)
type ecbEncrypter struct {
	b         cipher.Block
	blockSize int
}

type ecbDecrypter struct {
	b         cipher.Block
	blockSize int
}

func NewECBEncrypter(b cipher.Block) cipher.BlockMode {
	return &ecbEncrypter{
		b:         b,
		blockSize: b.BlockSize(),
	}
}

func NewECBDecrypter(b cipher.Block) cipher.BlockMode {
	return &ecbDecrypter{
		b:         b,
		blockSize: b.BlockSize(),
	}
}

func (x *ecbEncrypter) BlockSize() int { return x.blockSize }

func (x *ecbEncrypter) CryptBlocks(dst, src []byte) {
	if len(src)%x.blockSize != 0 {
		panic("crypto/cipher: input not full blocks")
	}
	if len(dst) < len(src) {
		panic("crypto/cipher: output smaller than input")
	}
	for len(src) > 0 {
		x.b.Encrypt(dst, src[:x.blockSize])
		src = src[x.blockSize:]
		dst = dst[x.blockSize:]
	}
}

func (x *ecbDecrypter) BlockSize() int { return x.blockSize }

func (x *ecbDecrypter) CryptBlocks(dst, src []byte) {
	if len(src)%x.blockSize != 0 {
		panic("crypto/cipher: input not full blocks")
	}
	if len(dst) < len(src) {
		panic("crypto/cipher: output smaller than input")
	}
	for len(src) > 0 {
		x.b.Decrypt(dst, src[:x.blockSize])
		src = src[x.blockSize:]
		dst = dst[x.blockSize:]
	}
}

func (c *domain.ConnectRequest) getPort() int {
	if c.Port != 0 {
		return c.Port
	}
	if c.ConnectionType == "telnet" {
		return 23
	}
	if c.ConnectionType == "ssh" {
		return 22
	}
	return 23
}