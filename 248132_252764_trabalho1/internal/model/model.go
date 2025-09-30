package model

import (
	"fmt"
	"sync"
	"time"
)

// RequestType define o tipo de requisição
type RequestType int

const (
	CPUIntensive RequestType = iota
	IOIntensive
	Mixed
)

func (rt RequestType) String() string {
	switch rt {
	case CPUIntensive:
		return "CPU"
	case IOIntensive:
		return "IO"
	case Mixed:
		return "Mixed"
	default:
		return "Unknown"
	}
}

// Request representa uma requisição no sistema
type Request struct {
	ID          int
	Type        RequestType
	CPUTime     time.Duration   // Tempo de processamento CPU
	IOTime      time.Duration   // Tempo de I/O (sleep)
	CreatedAt   time.Time       // Quando foi criada
	StartedAt   time.Time       // Quando começou a ser processada
	CompletedAt time.Time       // Quando foi completada
	ServerID    int             // Qual servidor processou
	LbWg        *sync.WaitGroup // WaitGroup do load balancer, para notificar quando a requisição foi completada
}

// ResponseTime calcula o tempo total de resposta
func (r *Request) ResponseTime() time.Duration {
	if r.CompletedAt.IsZero() {
		return 0
	}
	return r.CompletedAt.Sub(r.CreatedAt)
}

// WaitTime calcula o tempo de espera na fila
func (r *Request) WaitTime() time.Duration {
	if r.StartedAt.IsZero() {
		return 0
	}
	return r.StartedAt.Sub(r.CreatedAt)
}

// ProcessingTime calcula o tempo de processamento
func (r *Request) ProcessingTime() time.Duration {
	if r.StartedAt.IsZero() || r.CompletedAt.IsZero() {
		return 0
	}
	return r.CompletedAt.Sub(r.StartedAt)
}

// ServerState representa o estado de um servidor
type ServerState int

const (
	Idle ServerState = iota
	Busy
)

func (s ServerState) String() string {
	switch s {
	case Idle:
		return "Idle"
	case Busy:
		return "Busy"
	default:
		return "Unknown"
	}
}

// ServerMetrics contém métricas de um servidor
type ServerMetrics struct {
	ID             int
	RequestsServed int
	TotalBusyTime  time.Duration
	QueueSize      int
	MaxQueueSize   int
	CurrentState   ServerState
	Utilization    float64 // Percentual de utilização
}

// LoadBalancerMetrics contém métricas de um load balancer
type LoadBalancerMetrics struct {
	Strategy        string
	RequestsPerSec  float64
	Throughput      float64       // Requisições completadas por segundo
	AvgResponseTime time.Duration // Tempo médio de resposta
	AvgWaitTime     time.Duration // Tempo médio de espera
	TotalRequests   int
	CompletedReqs   int
	ServerMetrics   []ServerMetrics
	TestDuration    time.Duration
}

// SimulationConfig contém configurações da simulação
type SimulationConfig struct {
	// Configurações de carga
	MinReqPerSec  int // Mínimo de requisições por segundo
	MaxReqPerSec  int // Máximo de requisições por segundo
	ReqPerSecStep int // Incremento de requisições por segundo

	// Configurações de requisições
	MinCPUTime time.Duration // Tempo mínimo de CPU
	MaxCPUTime time.Duration // Tempo máximo de CPU
	MinIOTime  time.Duration // Tempo mínimo de I/O
	MaxIOTime  time.Duration // Tempo máximo de I/O

	// Distribuição de tipos de requisição (percentuais)
	CPUPercent   int // Percentual de requisições CPU-intensive
	IOPercent    int // Percentual de requisições I/O-intensive
	MixedPercent int // Percentual de requisições mistas

	// Configurações de servidores
	NumServers int // Número de servidores por load balancer

	RequestMultiplier int // Fator multiplicador: requisições = reqPerSec * RequestMultiplier
}

// DefaultConfig retorna uma configuração padrão
func DefaultConfig() *SimulationConfig {
	return &SimulationConfig{
		MinReqPerSec:  5,
		MaxReqPerSec:  50,
		ReqPerSecStep: 5,

		MinCPUTime: 30 * time.Millisecond,
		MaxCPUTime: 70 * time.Millisecond,
		MinIOTime:  30 * time.Millisecond,
		MaxIOTime:  70 * time.Millisecond,

		CPUPercent:   25,
		IOPercent:    60,
		MixedPercent: 15,

		NumServers: 3,

		RequestMultiplier: 20,
	}
}

// Validate verifica se a configuração é válida
func (c *SimulationConfig) Validate() error {
	if c.CPUPercent+c.IOPercent+c.MixedPercent != 100 {
		return fmt.Errorf("percentuais de tipos de requisição devem somar 100")
	}
	if c.MinReqPerSec > c.MaxReqPerSec {
		return fmt.Errorf("MinReqPerSec deve ser <= MaxReqPerSec")
	}
	if c.ReqPerSecStep <= 0 {
		return fmt.Errorf("ReqPerSecStep deve ser > 0")
	}
	return nil
}
