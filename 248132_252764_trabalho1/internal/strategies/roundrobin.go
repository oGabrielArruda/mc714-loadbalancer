package strategies

import (
	"sync"

	"loadbalancerapp/internal/model"
)

// RoundRobinStrategy implementa a estratégia Round Robin
type RoundRobinStrategy struct {
	counter int
	mutex   sync.Mutex
}

// NewRoundRobinStrategy cria uma nova instância da estratégia Round Robin
func NewRoundRobinStrategy() *RoundRobinStrategy {
	return &RoundRobinStrategy{
		counter: 0,
	}
}

// SelectServer seleciona o próximo servidor na sequência Round Robin
func (rr *RoundRobinStrategy) SelectServer(servers []model.ServerInterface) model.ServerInterface {
	if len(servers) == 0 {
		return nil
	}
	
	rr.mutex.Lock()
	defer rr.mutex.Unlock()
	
	server := servers[rr.counter%len(servers)]
	rr.counter++
	
	return server
}

// Name retorna o nome da estratégia
func (rr *RoundRobinStrategy) Name() string {
	return "RoundRobin"
}
