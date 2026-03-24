<p align="center">
  <img src="https://www.unirv.edu.br/icones2023/logo_24.png" alt="Logo UniRV"/>
</p>

<h1 align="center">
 Introdução à Linguagem GO
</h1>

## Estrutura

- **go.mod** — módulo iniciogo
- **exercicio1/main.go**: calculadora: lê dois float64 e uma string com a operação (+, -, *, /), switch chama somar, subtrair, multiplicar ou dividir, e imprime com %.2f. Divisão por zero mostra mensagem e encerra sem panic.
- **exercicio2/main.go**: três notas com fmt.Scan, função media, if / else if / else para Aprovado (≥ 7), Recuperação (≥ 5 e < 7), Reprovado (< 5).
- **exercicio3/main.go**: array [5]int preenchido em um for, funções soma, maior, contarPares, saída dos cinco números na ordem e dos três resultados.

## Como rodar

```bash
cd c:\Users\Joao\Documents\iniciogo\exercicio1
go run .

cd ..\exercicio2
go run .

cd ..\exercicio3
go run .
```

Os três pacotes compilaram com go build sem erros
