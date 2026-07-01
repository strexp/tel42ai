package telecom

// Client defines the interface for telecom operations.
type Client interface {
	Answer() error
	Hangup() error
	SayTTS(text string) error
	SayTTSWithInput(text string, mode string) (string, error)
	SetMusicOnHold() error
	StopMusicOnHold() error
	Transfer(target string) error
}
