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

### Como testar o timeout

O limite é de 1 segundo. Para simular APIs lentas sem alterar o código, use um "proxy mudo": um processo que aceita a conexão e nunca responde. O cliente HTTP do Go respeita as variáveis `HTTP_PROXY` e `HTTPS_PROXY`, então as requisições ficam presas nele até o timeout.

1. Em um terminal, suba o proxy mudo na porta 8080 com **uma** das opções:

```bash
# netcat (versão OpenBSD)
nc -l 8080

# ou Python, sem instalar nada
python3 -c "import socket,time; s=socket.socket(); s.bind(('127.0.0.1',8080)); s.listen(); time.sleep(3600)"
```

2. Em outro terminal, rode o programa apontando para ele:

```bash
HTTP_PROXY=http://127.0.0.1:8080 HTTPS_PROXY=http://127.0.0.1:8080 go run main.go 90810240
```

3. Depois de 1 segundo, a saída esperada é:

```bash
Timeout: as APIs não responderam a tempo
```

O programa termina com código de saída 1 (confira com `echo $?`). Encerre o proxy com `Ctrl+C`. As variáveis valem só para aquele comando.
