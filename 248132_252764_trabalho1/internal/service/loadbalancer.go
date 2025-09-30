package service

import (
	"fmt"
	"sync"
	"time"

	"loadbalancerapp/internal/model"
)

// LoadBalancer coordena múltiplos servidores usando uma estratégia
type LoadBalancer struct {
	strategy     model.Strategy
	servers      []*Server
	requestCount int
	mutex        sync.RWMutex
	startTime    time.Time
	wg           *sync.WaitGroup
}

// NewLoadBalancer cria um novo load balancer
func NewLoadBalancer(strategy model.Strategy, numServers int) *LoadBalancer {
	servers := make([]*Server, numServers)
	for i := 0; i < numServers; i++ {
		servers[i] = NewServer(i)
	}

	return &LoadBalancer{
		strategy:  strategy,
		servers:   servers,
		startTime: time.Now(),
		wg:        &sync.WaitGroup{},
	}
}

// Start inicia todos os servidores
func (lb *LoadBalancer) Start() {
	for _, server := range lb.servers {
		server.Start()
	}
}

// Stop para todos os servidores
func (lb *LoadBalancer) Stop() {
	for _, server := range lb.servers {
		server.Stop()
	}
}

// HandleRequest processa uma nova requisição
func (lb *LoadBalancer) HandleRequest(req *model.Request) {
	lb.mutex.Lock()
	lb.requestCount++
	reqID := lb.requestCount
	lb.mutex.Unlock()

	req.ID = reqID
	req.CreatedAt = time.Now()
	req.LbWg = lb.wg

	// Converte slice de *Server para []model.ServerInterface
	allServers := make([]model.ServerInterface, len(lb.servers))
	for i, s := range lb.servers {
		allServers[i] = s
	}

	// Seleciona o servidor usando a estratégia
	selectedServer := lb.strategy.SelectServer(allServers)
	if selectedServer != nil {
		selectedServer.AddRequest(req)
		lb.wg.Add(1)
	}
}

// GetMetrics calcula e retorna as métricas do load balancer
func (lb *LoadBalancer) GetMetrics(testDuration time.Duration) *model.LoadBalancerMetrics {
	lb.mutex.RLock()
	defer lb.mutex.RUnlock()

	completedReqs := lb.getAllCompletedRequests()

	metrics := &model.LoadBalancerMetrics{
		Strategy:      lb.strategy.Name(),
		TotalRequests: lb.requestCount,
		CompletedReqs: len(completedReqs),
		TestDuration:  testDuration,
		ServerMetrics: make([]model.ServerMetrics, len(lb.servers)),
	}

	// Calcula throughput
	if testDuration.Seconds() > 0 {
		metrics.Throughput = float64(metrics.CompletedReqs) / testDuration.Seconds()
	}

	// Calcula tempos médios
	if len(completedReqs) > 0 {
		var totalResponseTime, totalWaitTime time.Duration

		for _, req := range completedReqs {
			totalResponseTime += req.ResponseTime()
			totalWaitTime += req.WaitTime()
		}

		metrics.AvgResponseTime = totalResponseTime / time.Duration(len(completedReqs))
		metrics.AvgWaitTime = totalWaitTime / time.Duration(len(completedReqs))
	}

	// Coleta métricas dos servidores
	for i, server := range lb.servers {
		metrics.ServerMetrics[i] = server.GetMetrics()
	}

	return metrics
}

// Reset limpa as métricas para um novo teste
func (lb *LoadBalancer) Reset() {
	lb.mutex.Lock()
	defer lb.mutex.Unlock()

	lb.requestCount = 0
	lb.startTime = time.Now()

	// Reset das métricas dos servidores
	for _, server := range lb.servers {
		server.mutex.Lock()
		server.metrics = &model.ServerMetrics{
			ID:           server.ID,
			CurrentState: server.state,
		}
		server.startTime = time.Now()
		server.mutex.Unlock()
	}
}

func (lb *LoadBalancer) getAllCompletedRequests() []*model.Request {
	completed := make([]*model.Request, 0)
	for _, server := range lb.servers {
		completed = append(completed, server.GetCompletedRequests()...)
	}
	return completed
}

func (lb *LoadBalancer) GetTotalCompletedRequests() int {
	total := 0
	for _, server := range lb.servers {
		total += len(server.GetCompletedRequests())
	}
	return total
}

func (lb *LoadBalancer) WaitForAllRequestsToComplete() {
	// Aguarda todas as requisições serem processadas
	fmt.Printf("Aguardando processamento de %d requisições...", lb.requestCount)

	lb.wg.Wait()

	fmt.Printf(" Concluído!\n")
}
