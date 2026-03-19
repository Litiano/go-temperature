### Instruções

#### 1 - Executar testes:
```shell
docker build --target=builder -t temperature-api .
docker run --rm temperature-api go test ./infra/temperature -v
```

#### 2 - API no CloudRun
[Link](https://go-gcp-cloud-run-868668479722.us-central1.run.app/temperature?cep=12345678)

Altere para um CEP válido no parâmetro da URL.

