package strategies

import (
	"math/rand"
	"time"

	"loadbalancerapp/internal/model"
)

// RandomStrategy implementa a estratégia de seleção aleatória
type RandomStrategy struct {
	rand *rand.Rand
}

// NewRandomStrategy cria uma nova instância da estratégia aleatória
func NewRandomStrategy() *RandomStrategy {
	return &RandomStrategy{
		rand: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// SelectServer seleciona um servidor aleatoriamente
func (r *RandomStrategy) SelectServer(servers []model.ServerInterface) model.ServerInterface {
	if len(servers) == 0 {
		return nil
	}
	
	index := r.rand.Intn(len(servers))
	return servers[index]
}

// Name retorna o nome da estratégia
func (r *RandomStrategy) Name() string {
	return "Random"
}
