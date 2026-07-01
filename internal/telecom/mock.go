package telecom

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// MockClient implements Client for CLI testing without AGI.
type MockClient struct {
	reader *bufio.Reader
}

// NewMockClient creates a new mock client reading from stdin.
func NewMockClient() *MockClient {
	return &MockClient{reader: bufio.NewReader(os.Stdin)}
}

func (m *MockClient) Answer() error {
	fmt.Println("[CLI] Call answered")
	return nil
}

func (m *MockClient) Hangup() error {
	fmt.Println("[CLI] Call hung up")
	return nil
}

func (m *MockClient) SayTTS(text string) error {
	fmt.Printf("[TTS] %s\n", text)
	fmt.Println("[MOH] started")
	return nil
}

func (m *MockClient) SayTTSWithInput(text string, mode string) (string, error) {
	fmt.Printf("[TTS] %s\n", text)
	fmt.Print("[Input] Enter input during TTS (or press Enter to skip): ")
	input, _ := m.reader.ReadString('\n')
	fmt.Println("[MOH] started")
	return strings.TrimSpace(input), nil
}

func (m *MockClient) SetMusicOnHold() error {
	fmt.Println("[MOH] started")
	return nil
}

func (m *MockClient) StopMusicOnHold() error {
	fmt.Println("[MOH] stopped")
	return nil
}

func (m *MockClient) Transfer(target string) error {
	fmt.Printf("[CLI] Transferring to %s\n", target)
	return nil
}
