# Criptografia Tropical

Este repositório contém uma implementação autoral e completa de um criptossistem (assimétrico e simétrico) baseado na Geometria Tropical. O projeto estende o problema *Learning With Errors* (LWE) para construir protocolos de Acordo de Chaves (Diffie-Hellman) e Cifração Pública (ElGamal), além de introduzir a cifra de bloco simétrica TropiFeistel.

O motor do sistema utiliza o Semianel Min-Plus (T = (Z U {∞}, ⊕, ⊗)) com operações de convoluções cíclicas de matrizes circulantes, executadas em arquitetura de tempo constante.

## Estrutura do Repositório

```text
├── exec/
│   └── main.go                        # Demo executável para mostrar o Desempenho (Diffie-Hellman / ElGamal / TropiFeistel)
├── pkg/
│   ├── algebra/
│   │   ├── tropical.go                # Definição do semianel e convolução cíclica LWE
│   │   └── tropical_benchmark_test.go # Benchmarks
│   ├── crypto/
│   │   ├── dh.go                      # Protocolo Diffie-Hellman LWE
│   │   ├── elgamal.go                 # Protocolo ElGamal
│   │   ├── tropifeistel.go            # Criptossistema Simétrico
│   │   ├── crypto_test.go             # Testes Funcionais da arquitetura assimétrica
│   │   ├── crypto_benchmark_test.go   # Benchmarks do DH e ElGamal
│   │   └── tropifeistel_test.go       # Teste e Benchmarks da cifra simétrica
│   └── utils/
│       └── noise.go                   # Geração de Entropia e Distribuição Binomial Centrada
├── go.mod

```

## Mapeamento do Código no Relatório

| Componente do Edital | Implementação no Código | Relatório |
| --- | --- | --- |
| **Definição do Grupo** | `pkg/algebra/tropical.go` | Seção 1.2: Semianel Tropical |
| **Operação Binária** | `pkg/algebra/tropical.go` | Seção 2.2: Convolução Cíclica |
| **Elemento Gerador** | `pkg/utils/noise.go` | Seção 3.2: AES-CTR e a Semente |
| **Problema Matemático** | `pkg/utils/noise.go` | Seção 4.1: O Problema LWE |
| **Diffie-Hellman** | `pkg/crypto/dh.go` | Seção 5: Implementação do Diffie-Hellman |
| **Estabilidade do Ruído** | `pkg/crypto/dh.go` | Seção 5.4: Troca de Segredo |
| **ElGamal** | `pkg/crypto/elgamal.go` | Seção 6: Implementação ElGamal |
| **Cifra Simétrica** | `pkg/crypto/tropifeistel.go` | Seção 8: TropiFeistel (Parte II) |
| **Defesa Diferencial** | `pkg/crypto/tropifeistel_test.go` | Seção 11: Análise de Segurança |

## Parametrização do Grupo

O grupo algébrico não possui dimensões fixas em código. O comportamento do anel é completamente parametrizável através da estrutura `TropicalGroup`, permitindo a modificação dinâmica do espaço vetorial, do módulo e da severidade do ruído:

```go
type TropicalGroup struct {
    N    int // Dimensão do vetor/matriz
    Q    int // Módulo
    Beta int // Limite da distribuição do erro
}

```

## Integração Simétrica-Assimétrica

O vetor de 32 bytes gerado como segredo compartilhado no protocolo Diffie-Hellman (`secretAlice` / `secretBob`) atua de forma nativa e ideal como a chave mestra (`masterKey`) de inicialização da cifra de bloco simétrica TropiFeistel.

## Como Executar

### Pré-requisitos

* Go compiler (versão 1.21 ou superior)

### 1. Demonstração de Desempenho em Tempo Real

Para executar o fluxo completo de comunicação assíncrona entre duas partes, mostrando o desempenho, execute:

```bash
go run exec/main.go

```

### 2. Execução dos Testes Funcionais e de Segurança

Para rodar os testes automatizados (comprovação da DFR nula, Efeito Avalanche Estrito e mitigação de linearidade):

```bash
go test ./pkg/crypto/ -v

```

### 3. Execução dos Benchmarks (Eficiência de Processamento/Velocidade/Memória)

```bash
go test -bench="." -benchmem -count=1 ./pkg/crypto

```