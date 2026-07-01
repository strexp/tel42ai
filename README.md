# tel42ai

A high-customization interactive AI IVR for Asterisk AGI.

## Configuration Directory

By default, the program looks for configuration files in `/etc/tel42ai/`. You can override this using the `-config-dir` CLI flag.
The directory must contain two files:
- `config.yaml`: The main configuration file.
- `AGENTS.*.md`: The system prompt defining the AI's persona and rules. (`AGENTS.common.md` is required for common prompts)

## config.yaml Usage & Examples

The `config.yaml` manages API credentials, IVR limits, and dynamic actions (tools) that the LLM can trigger.

```yaml
openai:
  base_url: "https://api.openai.com/v1"
  api_key: "sk-your-key-here"
  model: "gpt-4o"

ivr:
  max_turns: 15                 # Max interaction turns before forcing hangup
  max_speech_length: 200        # Max characters per TTS prompt (prevents rambling)
  context_limit_msg: "Session time limit exceeded. Goodbye."

actions:
  # Dynamic actions the LLM can use. They are injected as function calling tools.
  - name: "transfer_to_support"
    description: "Use this action to transfer the call to the technical support department."
    action_type: "transfer"
    target: "SIP/2000"
    
  - name: "transfer_to_sales"
    description: "Use this action when the user wants to buy products or talk to sales."
    action_type: "transfer"
    target: "SIP/3000"
```

## Running & Testing

To test the IVR logic locally without Asterisk via the CLI:
```bash
./bin/tel42ai -config-dir=/etc/tel42ai -cli
```
