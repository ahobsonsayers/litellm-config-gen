# LiteLLM Config Generator

Generates LiteLLM config with API key rotation from YAML input.

## Run

```bash
go run main.go
# or
task run
```

Creates `output/config.yaml` from `input.yaml`.

## Input Format

`input.yaml`:

```yaml
providers:
  provider-name:  # e.g. cerebras
    models:
      - id: my-model-1  # e.g. zai-glm-4.6
        name: My Model 1  # e.g. GLM 4.6
        rpm: 10  # requests per minute
        tpm: 60000  # tokens per minute
      - id: my-model-2
        name: My Model 2
        rpm: 10
        tpm: 60000
    api-keys:
      - api-key-1
      - api-key-2
```

## Output

`output/config.yaml`:

```yaml
litellm_settings:
  drop_params: true

model_list:
  # ---------------------------------------------------------
  # provider-name
  # ---------------------------------------------------------

  - model_name: my-model-1
    litellm_params:
      model: provider-name/My Model 1
      api_key: api-key-1
      rpm: 10
      tpm: 60000

  - model_name: my-model-2
    litellm_params:
      model: provider-name/My Model 2
      api_key: api-key-1
      rpm: 10
      tpm: 60000

  # ---------------------------------------------------------

  - model_name: my-model-1
    litellm_params:
      model: provider-name/My Model 1
      api_key: api-key-2
      rpm: 10
      tpm: 60000

  - model_name: my-model-2
    litellm_params:
      model: provider-name/My Model 2
      api_key: api-key-2
      rpm: 10
      tpm: 60000

```