package telecom

import (
	"fmt"
	"log"

	"github.com/zaf/agi"
)

// AGIClient implements Client using Asterisk AGI protocol.
type AGIClient struct {
	sess *agi.Session
}

// NewAGIClient creates a new AGI client and initializes the session.
func NewAGIClient() *AGIClient {
	sess := agi.New()
	if err := sess.Init(nil); err != nil {
		log.Fatalf("Failed to initialize AGI session: %v", err)
	}
	return &AGIClient{sess: sess}
}

func (c *AGIClient) Answer() error {
	_, err := c.sess.Answer()
	return err
}

func (c *AGIClient) Hangup() error {
	_, err := c.sess.Hangup()
	return err
}

func (c *AGIClient) SayTTS(text string) error {
	// Uses custom tel42edgetts script via AGI
	_, err := c.sess.Exec("AGI", fmt.Sprintf("/usr/local/bin/tel42edgetts,\"%s\"", text))
	if err != nil {
		return err
	}
	// 播报结束后重新启动 MOH，覆盖 LLM 思考期间的等待时段
	// （tel42edgetts 自身会停止 MOH，因此播放前不需要本程序关 MOH）
	_, _ = c.sess.SetMusic("on", "default")
	return nil
}

func (c *AGIClient) SayTTSWithInput(text string, mode string) (string, error) {
	// Enable IVR mode for tel42edgetts to allow user input during playback
	// mode should be "single" or "hash"
	_, err := c.sess.Exec("AGI", fmt.Sprintf("/usr/local/bin/tel42edgetts,-ivr,-ivr-mode,%s,\"%s\"", mode, text))
	if err != nil {
		return "", err
	}

	// Retrieve user input from TTS_USERINPUT variable set by tel42edgetts
	reply, err := c.sess.GetVariable("TTS_USERINPUT")
	if err != nil {
		return "", err
	}

	// 收键完成后重新启动 MOH，覆盖 LLM 处理用户输入期间的等待时段
	_, _ = c.sess.SetMusic("on", "default")
	return reply.Dat, nil
}

func (c *AGIClient) SetMusicOnHold() error {
	_, err := c.sess.SetMusic("on", "default")
	return err
}

func (c *AGIClient) StopMusicOnHold() error {
	_, err := c.sess.SetMusic("off")
	return err
}

func (c *AGIClient) Transfer(target string) error {
	_, err := c.sess.Exec("Transfer", target)
	return err
}
