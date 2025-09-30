package model

import "time"

// Strategy define a interface para estratégias de load balancing
type Strategy interface {
	SelectServer(servers []ServerInterface) ServerInterface
	Name() string
}

// ServerInterface define a interface que os servidores devem implementar
type ServerInterface interface {
	GetLoad() time.Duration
	GetQueueSize() int
	GetState() ServerState
	AddRequest(req *Request)
}
