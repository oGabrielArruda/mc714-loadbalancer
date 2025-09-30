package strategies

import "loadbalancerapp/internal/model"

// ShortestQueueStrategy implementa a estratégia de menor fila
type ShortestQueueStrategy struct{}

// NewShortestQueueStrategy cria uma nova instância da estratégia de menor fila
func NewShortestQueueStrategy() *ShortestQueueStrategy {
	return &ShortestQueueStrategy{}
}

// SelectServer seleciona o servidor com menor carga (fila + processamento)
func (sq *ShortestQueueStrategy) SelectServer(servers []model.ServerInterface) model.ServerInterface {
	if len(servers) == 0 {
		return nil
	}

	selectedServer := servers[0]
	minLoad := servers[0].GetLoad()

	for _, server := range servers[1:] {
		load := server.GetLoad()
		if load < minLoad {
			minLoad = load
			selectedServer = server
		}
	}

	return selectedServer
}

// Name retorna o nome da estratégia
func (sq *ShortestQueueStrategy) Name() string {
	return "ShortestQueue"
}
