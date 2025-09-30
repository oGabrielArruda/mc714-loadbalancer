# Load Balancer Simulator (Go)

Este projeto implementa um simulador completo de balanceadores de carga em Go para análise de performance de diferentes estratégias de distribuição de requisições.

## ⚡ Quick Start com Docker
```bash
# 1. Clone o repositório
git clone <repo-url>
cd 248132_252764_trabalho1

# 2. Execute a simulação
docker build -t loadbalancer-sim .
docker run --rm -v $(pwd)/data:/app/data loadbalancer-sim

# 3. Gere os gráficos localmente
pip install -r requirements.txt
python3 scripts/generate_plots.py

# 4. Verifique os resultados em ./data/
ls -la data/
```

## 🎯 Objetivo

Comparar o desempenho de 3 estratégias de load balancing sob diferentes cargas de trabalho:
- **Random Choice**: Seleção aleatória de servidores
- **Round Robin**: Distribuição sequencial circular  
- **Shortest Queue**: Seleção baseada na menor carga efetiva

## 📊 Características da Simulação

### Configuração Padrão
- **Carga variável**: 5-50 req/s (incremento de 5 req/s)
- **Requisições por teste**: 20x a carga (ex: 5 req/s = 100 requisições)
- **Servidores**: 3 por load balancer
- **Tipos de requisição**:
  - 25% CPU-intensive (30-70ms processamento)
  - 60% I/O-intensive (30-70ms sleep)
  - 15% Mixed (combinação CPU + I/O)

### Métricas Coletadas
- **Throughput**: Requisições completadas por segundo
- **Tempo de resposta médio**: Latência fim-a-fim
- **Utilização dos servidores**: Percentual de tempo ocupado
- **Tamanho das filas**: Máximo e médio por servidor
- **Taxa de conclusão**: Percentual de requisições completadas

## 🏗️ Arquitetura

```
248132_252764_trabalho1/
├── cmd/app/main.go              # Orquestração principal
├── internal/
│   ├── model/                   # Estruturas de dados e interfaces
│   │   ├── model.go            # Request, ServerMetrics, Config
│   │   └── interfaces.go       # Strategy e ServerInterface
│   ├── service/                 # Componentes principais
│   │   ├── server.go           # Simulação de servidores
│   │   └── loadbalancer.go     # Coordenação de load balancers
│   ├── strategies/              # Estratégias de balanceamento
│   │   ├── random.go
│   │   ├── roundrobin.go
│   │   └── shortestqueue.go
│   └── metrics/                 # Coleta e exportação de dados
│       └── collector.go
├── data/                        # Resultados exportados (CSV)
├── scripts/                     # Scripts de análise
│   └── generate_plots.py       # Geração de gráficos
├── Dockerfile                   # Containerização da aplicação
├── .dockerignore               # Arquivos ignorados no build
└── requirements.txt             # Dependências Python
```

## 🚀 Execução

### 🐳 Execução com Docker (Recomendado)

#### Pré-requisitos
- Docker instalado

#### Executar Simulação
```bash
# Build da imagem
docker build -t loadbalancer-sim .

# Executar simulação (dados salvos em volume)
docker run --rm -v $(pwd)/data:/app/data loadbalancer-sim

# Ou executar com bind mount personalizado
docker run --rm -v /caminho/para/resultados:/app/data loadbalancer-sim
```

### 💻 Execução Local

#### Pré-requisitos
- Go 1.21+ 
- Python 3.8+ (para gráficos)

#### Executar Simulação
```bash
# Executar simulação completa
go run ./cmd/app

# Ou compilar e executar
go build -o loadbalancer ./cmd/app
./loadbalancer
```

#### Gerar Gráficos
```bash
# Instalar dependências Python
pip install -r requirements.txt

# Gerar gráficos (após executar a simulação)
python3 scripts/generate_plots.py
```

### 🛠️ Troubleshooting

#### Problemas com Volumes
```bash
# Linux/macOS: Verificar permissões
sudo chown -R $USER:$USER ./data

# Windows: Usar path absoluto
docker run --rm -v C:\caminho\completo\data:/app/data loadbalancer-sim
```

#### Verificar Logs
```bash
# Ver logs detalhados
docker run --rm -v $(pwd)/data:/app/data loadbalancer-sim 2>&1 | tee simulation.log
```

## 📈 Resultados

A simulação gera os seguintes arquivos em `./data/`:

### 📊 Gráficos (gerados pelo script Python)
1. **`performance_comparison.png`**: Gráficos comparativos de performance
2. **`response_time_comparison.png`**: Análise de tempos de resposta
3. **`server_analysis.png`**: Análise detalhada dos servidores
4. **`wait_time_analysis.png`**: Análise de tempos de espera

### 📋 Dados CSV (gerados pela simulação Go/Docker)
5. **`summary.csv`**: Métricas consolidadas por teste
6. **`server_metrics.csv`**: Dados detalhados de cada servidor  
7. **`graph_data.csv`**: Dados otimizados para gráficos

### 📋 Dados Adicionais (gerados pelo script Python local)
8. **`strategy_statistics.csv`**: Estatísticas detalhadas por estratégia

## ⚙️ Configuração

Para personalizar a simulação, modifique os parâmetros em `internal/model/model.go`:

```go
func DefaultConfig() *SimulationConfig {
    return &SimulationConfig{
        MinReqPerSec:  5,        // Carga mínima
        MaxReqPerSec:  50,       // Carga máxima  
        ReqPerSecStep: 5,        // Incremento
        
        MinCPUTime: 30 * time.Millisecond,
        MaxCPUTime: 70 * time.Millisecond,
        MinIOTime:  30 * time.Millisecond,
        MaxIOTime:  70 * time.Millisecond,
        
        CPUPercent:   25,        // % requisições CPU
        IOPercent:    60,        // % requisições I/O
        MixedPercent: 15,        // % requisições mistas
        
        NumServers: 3,
        RequestMultiplier: 20,   // Fator multiplicador de requisições
    }
}
```

## 📋 Exemplo de Saída

```
=== Simulador de Load Balancers ===
Configuração:
  Requisições/s: 5-50 (incremento: 5)
  Servidores por LB: 3
  Distribuição: 25% CPU, 60% I/O, 15% Mixed

Testando 5 req/s...
  Estratégia: Random... Throughput: 4.95 req/s, Tempo médio: 52.34ms
  Estratégia: RoundRobin... Throughput: 4.98 req/s, Tempo médio: 48.12ms
  Estratégia: ShortestQueue... Throughput: 5.00 req/s, Tempo médio: 45.89ms

[...]

=== RESUMO DOS RESULTADOS ===
Req/s      Estratégia      Throughput   Tempo Resp(ms)  Utilização(%)
------------------------------------------------------------------------
5          Random          4.95         52.34           8.25
5          RoundRobin      4.98         48.12           7.90
5          ShortestQueue   5.00         45.89           7.55
[...]
```

## 🔬 Análise dos Resultados

Os gráficos gerados permitem analisar:
- **Performance vs Carga**: Como cada estratégia se comporta sob diferentes cargas
- **Eficiência**: Razão entre throughput e requisições enviadas
- **Latência**: Tempo de resposta médio por estratégia
- **Balanceamento**: Distribuição de carga entre servidores
- **Utilização**: Eficiência no uso dos recursos

## 📝 Notas Técnicas

- **Simulação realística**: Combina processamento CPU e operações I/O
- **Thread-safe**: Implementação concorrente com mutexes
- **Métricas precisas**: Coleta de timestamps em pontos críticos
- **Exportação flexível**: Dados em CSV para análise externa
- **Visualização automática**: Scripts Python para gráficos

## 📄 Licença

Projeto acadêmico desenvolvido para a disciplina MC714 - Sistemas Distribuídos (UNICAMP).