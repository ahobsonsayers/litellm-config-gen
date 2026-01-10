# **LiteLLM Config Generator**

A very lightweight tool to generate a LiteLLM config from a combination of models and API keys

## **Motivation**

For certain LLM providers, I have multiple API keys (with access to the same models) that I would like to rotate through/loadbalance between.

Currently, to set up all of the API keys for each of the models so that LiteLLM will loadbalance between them, I have to manually specify the same model config entry many times, each time with a different API key.

This is very tedious and prone to error. For example, for 5 models and 4 API keys, I have to specify the same (slightly different) config entry 20 times 😞

To solve this issue, for each defined provider, this tool will take a list of models (and their details) and a list of API keys, and create a valid LiteLLM config file (in `output/config.yaml`) with config entries for all possible model and API key combinations/permutations.

## **Running**

You must have Go installed
Create `input.yaml`/`input.yml` with what format seen below in your current working directory.
Then run:

```bash
go run main.go
# or
task run
```

This will create `output/config.yaml` from the `input.yaml`/`input.yml` file.

## Input Format

`input.yaml`/`input.yml`:

```yaml
providers:
  provider-name: # e.g. cerebras
    models:
      - id: my-model-1 # e.g. zai-glm-4.6
        name: My Model 1 # e.g. GLM 4.6
        rpm: 10 # requests per minute
        tpm: 60000 # tokens per minute
      - id: my-model-2
        name: My Model 2
        rpm: 30
        tpm: 120000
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
      rpm: 30
      tpm: 120000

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
      rpm: 30
      tpm: 120000
```
