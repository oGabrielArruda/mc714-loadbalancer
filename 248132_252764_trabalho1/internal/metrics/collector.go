package metrics

import (
	"encoding/csv"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"time"

	"loadbalancerapp/internal/model"
)

// RequestGenerator gera requisições com características específicas
type RequestGenerator struct {
	config *model.SimulationConfig
	rand   *rand.Rand
}

// NewRequestGenerator cria um novo gerador de requisições
func NewRequestGenerator(config *model.SimulationConfig) *RequestGenerator {
	return &RequestGenerator{
		config: config,
		rand:   rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// GenerateRequest gera uma nova requisição baseada na configuração
func (rg *RequestGenerator) GenerateRequest() *model.Request {
	req := &model.Request{}

	// Determina o tipo de requisição baseado nas porcentagens
	randType := rg.rand.Intn(100)
	switch {
	case randType < rg.config.CPUPercent:
		req.Type = model.CPUIntensive
		req.CPUTime = rg.randomDuration(rg.config.MinCPUTime, rg.config.MaxCPUTime)
		req.IOTime = 0
	case randType < rg.config.CPUPercent+rg.config.IOPercent:
		req.Type = model.IOIntensive
		req.CPUTime = 0
		req.IOTime = rg.randomDuration(rg.config.MinIOTime, rg.config.MaxIOTime)
	default:
		req.Type = model.Mixed
		req.CPUTime = rg.randomDuration(rg.config.MinCPUTime, rg.config.MaxCPUTime)
		req.IOTime = rg.randomDuration(rg.config.MinIOTime, rg.config.MaxIOTime)
	}

	return req
}

// randomDuration gera uma duração aleatória entre min e max
func (rg *RequestGenerator) randomDuration(min, max time.Duration) time.Duration {
	if min == max {
		return min
	}
	diff := max - min
	randomNs := rg.rand.Int63n(int64(diff))
	return min + time.Duration(randomNs)
}

// SimulationResults contém os resultados de toda a simulação
type SimulationResults struct {
	Config  *model.SimulationConfig
	Results []TestResult
}

// TestResult contém os resultados de um teste específico
type TestResult struct {
	ReqPerSec         int
	LoadBalancerTests []LoadBalancerTest
}

// LoadBalancerTest contém os resultados de um load balancer específico
type LoadBalancerTest struct {
	Strategy string
	Metrics  *model.LoadBalancerMetrics
}

// ExportToCSV exporta os resultados para arquivos CSV
func (sr *SimulationResults) ExportToCSV(baseDir string) error {
	// Cria o diretório se não existir
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return fmt.Errorf("erro ao criar diretório: %v", err)
	}

	// Exporta resumo geral
	if err := sr.exportSummary(baseDir + "/summary.csv"); err != nil {
		return err
	}

	// Exporta métricas detalhadas dos servidores
	if err := sr.exportServerMetrics(baseDir + "/server_metrics.csv"); err != nil {
		return err
	}

	// Exporta dados para gráficos
	if err := sr.exportGraphData(baseDir + "/graph_data.csv"); err != nil {
		return err
	}

	return nil
}

// exportSummary exporta um resumo das métricas principais
func (sr *SimulationResults) exportSummary(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Cabeçalho
	header := []string{
		"ReqPerSec", "Strategy", "Throughput", "AvgResponseTime_ms",
		"AvgWaitTime_ms", "TotalRequests", "CompletedRequests", "CompletionRate",
	}
	writer.Write(header)

	// Dados
	for _, test := range sr.Results {
		for _, lbTest := range test.LoadBalancerTests {
			m := lbTest.Metrics
			completionRate := 0.0
			if m.TotalRequests > 0 {
				completionRate = float64(m.CompletedReqs) / float64(m.TotalRequests) * 100
			}

			row := []string{
				strconv.Itoa(test.ReqPerSec),
				lbTest.Strategy,
				fmt.Sprintf("%.2f", m.Throughput),
				fmt.Sprintf("%.2f", float64(m.AvgResponseTime.Nanoseconds())/1e6),
				fmt.Sprintf("%.2f", float64(m.AvgWaitTime.Nanoseconds())/1e6),
				strconv.Itoa(m.TotalRequests),
				strconv.Itoa(m.CompletedReqs),
				fmt.Sprintf("%.2f", completionRate),
			}
			writer.Write(row)
		}
	}

	return nil
}

// exportServerMetrics exporta métricas detalhadas dos servidores
func (sr *SimulationResults) exportServerMetrics(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Cabeçalho
	header := []string{
		"ReqPerSec", "Strategy", "ServerID", "RequestsServed",
		"Utilization", "MaxQueueSize", "FinalQueueSize",
	}
	writer.Write(header)

	// Dados
	for _, test := range sr.Results {
		for _, lbTest := range test.LoadBalancerTests {
			for _, serverMetric := range lbTest.Metrics.ServerMetrics {
				row := []string{
					strconv.Itoa(test.ReqPerSec),
					lbTest.Strategy,
					strconv.Itoa(serverMetric.ID),
					strconv.Itoa(serverMetric.RequestsServed),
					fmt.Sprintf("%.2f", serverMetric.Utilization),
					strconv.Itoa(serverMetric.MaxQueueSize),
					strconv.Itoa(serverMetric.QueueSize),
				}
				writer.Write(row)
			}
		}
	}

	return nil
}

// exportGraphData exporta dados otimizados para criação de gráficos
func (sr *SimulationResults) exportGraphData(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Cabeçalho
	header := []string{
		"ReqPerSec", "Random_Throughput", "RoundRobin_Throughput", "ShortestQueue_Throughput",
		"Random_AvgResponseTime", "RoundRobin_AvgResponseTime", "ShortestQueue_AvgResponseTime",
		"Random_Utilization", "RoundRobin_Utilization", "ShortestQueue_Utilization",
	}
	writer.Write(header)

	// Organiza dados por ReqPerSec
	for _, test := range sr.Results {
		row := []string{strconv.Itoa(test.ReqPerSec)}

		// Mapeia estratégias para facilitar acesso
		strategyMetrics := make(map[string]*model.LoadBalancerMetrics)
		for _, lbTest := range test.LoadBalancerTests {
			strategyMetrics[lbTest.Strategy] = lbTest.Metrics
		}

		// Adiciona throughput
		strategies := []string{"Random", "RoundRobin", "ShortestQueue"}
		for _, strategy := range strategies {
			if metrics, exists := strategyMetrics[strategy]; exists {
				row = append(row, fmt.Sprintf("%.2f", metrics.Throughput))
			} else {
				row = append(row, "0")
			}
		}

		// Adiciona tempo médio de resposta
		for _, strategy := range strategies {
			if metrics, exists := strategyMetrics[strategy]; exists {
				row = append(row, fmt.Sprintf("%.2f", float64(metrics.AvgResponseTime.Nanoseconds())/1e6))
			} else {
				row = append(row, "0")
			}
		}

		// Adiciona utilização média dos servidores
		for _, strategy := range strategies {
			if metrics, exists := strategyMetrics[strategy]; exists {
				avgUtil := 0.0
				if len(metrics.ServerMetrics) > 0 {
					totalUtil := 0.0
					for _, sm := range metrics.ServerMetrics {
						totalUtil += sm.Utilization
					}
					avgUtil = totalUtil / float64(len(metrics.ServerMetrics))
				}
				row = append(row, fmt.Sprintf("%.2f", avgUtil))
			} else {
				row = append(row, "0")
			}
		}

		writer.Write(row)
	}

	return nil
}
