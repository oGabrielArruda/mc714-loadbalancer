package service

import (
	"math/rand"
	"sync"
	"time"

	"loadbalancerapp/internal/model"
)

// Server representa um servidor que processa requisições
type Server struct {
	ID              int
	state           model.ServerState
	requestChan     chan *model.Request // Substitui queue slice
	metrics         *model.ServerMetrics
	mutex           sync.RWMutex
	startTime       time.Time
	stopCh          chan struct{}
	wg              sync.WaitGroup
	completedReqs   []*model.Request
	pendingWorkload time.Duration
}

// NewServer cria um novo servidor
func NewServer(id int) *Server {
	return &Server{
		ID:          id,
		state:       model.Idle,
		requestChan: make(chan *model.Request, 10000), // Buffer para evitar bloqueios
		metrics: &model.ServerMetrics{
			ID:           id,
			CurrentState: model.Idle,
		},
		stopCh:          make(chan struct{}),
		startTime:       time.Now(),
		pendingWorkload: 0,
	}
}

// Start inicia o servidor para processar requisições
func (s *Server) Start() {
	s.wg.Add(1)
	go s.processRequests()
}

// Stop para o servidor
func (s *Server) Stop() {
	close(s.stopCh)
	s.wg.Wait()
	s.updateUtilization()
}

// AddRequest adiciona uma requisição ao channel do servidor
func (s *Server) AddRequest(req *model.Request) {
	req.ServerID = s.ID

	s.mutex.Lock()
	s.pendingWorkload += req.CPUTime + req.IOTime
	s.mutex.Unlock()

	// Envia para o channel
	select {
	case s.requestChan <- req:
	default:
		// Se o channel estiver cheio, ainda assim aceita (bloqueia se necessário)
		s.requestChan <- req
	}
}

// GetQueueSize retorna o tamanho atual da fila (channel)
func (s *Server) GetQueueSize() int {
	return len(s.requestChan)
}

// GetState retorna o estado atual do servidor
func (s *Server) GetState() model.ServerState {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.state
}

// GetMetrics retorna uma cópia das métricas atuais
func (s *Server) GetMetrics() model.ServerMetrics {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	metrics := *s.metrics
	metrics.QueueSize = len(s.requestChan) // Usa tamanho do channel

	// Calcula utilização em tempo real
	totalTime := time.Since(s.startTime)
	if totalTime > 0 {
		metrics.Utilization = float64(s.metrics.TotalBusyTime) / float64(totalTime) * 100
	}

	return metrics
}

// GetLoad retorna a carga efetiva do servidor (channel + requisição sendo processada)
func (s *Server) GetLoad() time.Duration {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	return s.pendingWorkload
}

// processRequests processa requisições do channel em loop
func (s *Server) processRequests() {
	defer s.wg.Done()

	for {
		select {
		case <-s.stopCh:
			return
		case req := <-s.requestChan:
			// Processa a requisição recebida do channel
			s.processRequest(req)
		}
	}
}

// processRequest processa uma única requisição
func (s *Server) processRequest(req *model.Request) {
	// Marca o início do processamento
	req.StartedAt = time.Now()

	s.mutex.Lock()
	s.state = model.Busy
	s.metrics.CurrentState = model.Busy
	s.mutex.Unlock()

	processingStart := time.Now()

	// Simula o processamento baseado no tipo de requisição
	s.simulateProcessing(req)

	// Marca o fim do processamento
	req.CompletedAt = time.Now()
	s.completedReqs = append(s.completedReqs, req)

	s.mutex.Lock()

	// Atualiza as métricas do servidor
	s.state = model.Idle
	s.metrics.CurrentState = model.Idle
	s.metrics.RequestsServed++
	s.metrics.TotalBusyTime += time.Since(processingStart)
	s.pendingWorkload -= (req.CPUTime + req.IOTime)

	s.mutex.Unlock()

	// Notifica o load balancer que a requisição foi completada
	req.LbWg.Done()
}

// simulateProcessing simula o processamento de CPU e I/O
func (s *Server) simulateProcessing(req *model.Request) {
	switch req.Type {
	case model.CPUIntensive:
		s.simulateCPU(req.CPUTime)
	case model.IOIntensive:
		s.simulateIO(req.IOTime)
	case model.Mixed:
		// Para requisições mistas, faz metade CPU e metade I/O
		s.simulateCPU(req.CPUTime / 2)
		s.simulateIO(req.IOTime / 2)
		s.simulateCPU(req.CPUTime / 2)
		s.simulateIO(req.IOTime / 2)
	}
}

// simulateCPU simula trabalho intensivo de CPU
func (s *Server) simulateCPU(duration time.Duration) {
	start := time.Now()
	end := start.Add(duration)

	// Faz computações para simular carga de CPU
	for time.Now().Before(end) {
		// Operações matemáticas para consumir CPU
		for i := 0; i < 1000; i++ {
			_ = rand.Float64() * rand.Float64()
		}
	}
}

// simulateIO simula operações de I/O
func (s *Server) simulateIO(duration time.Duration) {
	time.Sleep(duration)
}

// updateUtilization calcula a utilização do servidor
func (s *Server) updateUtilization() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	totalTime := time.Since(s.startTime)
	if totalTime > 0 {
		s.metrics.Utilization = float64(s.metrics.TotalBusyTime) / float64(totalTime) * 100
	}
}

func (s *Server) GetCompletedRequests() []*model.Request {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	return s.completedReqs
}
