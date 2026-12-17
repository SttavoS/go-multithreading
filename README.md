# Go Multithreading

Programa de linha de comando que busca um CEP em duas APIs **ao mesmo tempo** ([BrasilAPI](https://brasilapi.com.br) e [ViaCEP](https://viacep.com.br)), usa **apenas a resposta mais rápida** e descarta a outra. Se nenhuma responder em **1 segundo**, exibe um erro de timeout.

**Conceitos usados:** goroutines, channels, `select`, `context` e `net/http`.

## Configuração e Inicialização

### Pré-requisitos

- Go 1.27

### Como rodar

1. **Clone o repositório**

```bash
git clone https://github.com/SttavoS/go-multithreading.git
cd go-multithreading
```

2. Rode o programa a partir da linha de comando passando o CEP como argumento, aceita apenas números e hífen.

```bash
go run main.go 90810240
```

### Exemplo de Saída:

```bash
Recebido de BrasilAPI os dados do CEP: 90810-240
Avenida Padre Cacique, Santa Tereza - Porto Alegre - RS
```
