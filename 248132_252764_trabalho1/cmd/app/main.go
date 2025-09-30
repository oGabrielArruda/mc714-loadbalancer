package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	"loadbalancerapp/internal/metrics"
	"loadbalancerapp/internal/model"
	"loadbalancerapp/internal/service"
	"loadbalancerapp/internal/strategies"
)

func main() {
	fmt.Println("=== Simulador de Load Balancers ===")

	config := model.DefaultConfig()

	// Valida a configuração
	if err := config.Validate(); err != nil {
		log.Fatalf("Configuração inválida: %v", err)
	}

	fmt.Printf("Configuração:\n")
	fmt.Printf("  Requisições/s: %d-%d (incremento: %d)\n",
		config.MinReqPerSec, config.MaxReqPerSec, config.ReqPerSecStep)
	fmt.Printf("  Servidores por LB: %d\n", config.NumServers)
	fmt.Printf("  Distribuição: %d%% CPU, %d%% I/O, %d%% Mixed\n",
		config.CPUPercent, config.IOPercent, config.MixedPercent)
	fmt.Println()

	// Executa a simulação
	results, err := runSimulation(config)
	if err != nil {
		log.Fatalf("Erro na simulação: %v", err)
	}

	// Exporta resultados
	fmt.Println("Exportando resultados...")
	if err := results.ExportToCSV("./data"); err != nil {
		log.Fatalf("Erro ao exportar resultados: %v", err)
	}

	// Exibe resumo
	printSummary(results)

	fmt.Println("\nSimulação concluída! Dados exportados para ./data/")
}

// runSimulation executa toda a simulação
func runSimulation(config *model.SimulationConfig) (*metrics.SimulationResults, error) {
	results := &metrics.SimulationResults{
		Config:  config,
		Results: make([]metrics.TestResult, 0),
	}

	// Para cada nível de carga
	for reqPerSec := config.MinReqPerSec; reqPerSec <= config.MaxReqPerSec; reqPerSec += config.ReqPerSecStep {
		fmt.Printf("Testando %d req/s...\n", reqPerSec)

		testResult := metrics.TestResult{
			ReqPerSec:         reqPerSec,
			LoadBalancerTests: make([]metrics.LoadBalancerTest, 0),
		}

		// Testa cada estratégia
		strategiesList := []model.Strategy{
			strategies.NewRandomStrategy(),
			strategies.NewRoundRobinStrategy(),
			strategies.NewShortestQueueStrategy(),
		}

		for _, strategy := range strategiesList {
			fmt.Printf("  Estratégia: %s... ", strategy.Name())

			lbMetrics, err := runLoadBalancerTest(strategy, config, reqPerSec)
			if err != nil {
				return nil, fmt.Errorf("erro no teste %s: %v", strategy.Name(), err)
			}

			testResult.LoadBalancerTests = append(testResult.LoadBalancerTests, metrics.LoadBalancerTest{
				Strategy: strategy.Name(),
				Metrics:  lbMetrics,
			})

			fmt.Printf("Throughput: %.2f req/s, Tempo médio: %.2fms\n",
				lbMetrics.Throughput, float64(lbMetrics.AvgResponseTime.Nanoseconds())/1e6)
		}

		results.Results = append(results.Results, testResult)
		fmt.Println()
	}

	return results, nil
}

// runLoadBalancerTest executa um teste para um load balancer específico
func runLoadBalancerTest(strategy model.Strategy, config *model.SimulationConfig, reqPerSec int) (*model.LoadBalancerMetrics, error) {
	// Cria o load balancer
	lb := service.NewLoadBalancer(strategy, config.NumServers)
	lb.Start()
	defer lb.Stop()

	// Cria o gerador de requisições
	reqGen := metrics.NewRequestGenerator(config)

	// Calcula intervalo entre requisições
	interval := time.Second / time.Duration(reqPerSec)

	// Inicia o teste
	var testDuration time.Duration

	testDuration = runFixedRequestsTest(lb, reqGen, reqPerSec*config.RequestMultiplier, interval)

	// Espera um pouco para requisições pendentes terminarem
	time.Sleep(time.Second)

	// Coleta métricas
	lbMetrics := lb.GetMetrics(testDuration)

	return lbMetrics, nil
}

// runFixedRequestsTest executa teste com número fixo de requisições
func runFixedRequestsTest(lb *service.LoadBalancer, reqGen *metrics.RequestGenerator, requestCount int, interval time.Duration) time.Duration {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	requestsSent := 0
	startTime := time.Now()

	// Gera requisições de forma controlada
	for requestsSent < requestCount {
		select {
		case <-ticker.C:
			req := reqGen.GenerateRequest()
			lb.HandleRequest(req)
			requestsSent++
		}
	}

	lb.WaitForAllRequestsToComplete()

	return time.Since(startTime)
}

// printSummary exibe um resumo dos resultados
func printSummary(results *metrics.SimulationResults) {
	fmt.Println("\n=== RESUMO DOS RESULTADOS ===")

	fmt.Printf("%-10s %-15s %-12s %-15s %-15s\n",
		"Req/s", "Estratégia", "Throughput", "Tempo Resp(ms)", "Utilização(%)")
	fmt.Println("------------------------------------------------------------------------")

	for _, test := range results.Results {
		for _, lbTest := range test.LoadBalancerTests {
			m := lbTest.Metrics

			// Calcula utilização média
			avgUtil := 0.0
			if len(m.ServerMetrics) > 0 {
				totalUtil := 0.0
				for _, sm := range m.ServerMetrics {
					totalUtil += sm.Utilization
				}
				avgUtil = totalUtil / float64(len(m.ServerMetrics))
			}

			fmt.Printf("%-10d %-15s %-12.2f %-15.2f %-15.2f\n",
				test.ReqPerSec,
				lbTest.Strategy,
				m.Throughput,
				float64(m.AvgResponseTime.Nanoseconds())/1e6,
				avgUtil)
		}

		if test.ReqPerSec%20 == 0 { // Linha separadora a cada alguns testes
			fmt.Println("------------------------------------------------------------------------")
		}
	}

	// Tabela resumo simples
	printResultsTable(results)
}

// printResultsTable exibe tabela resumo com médias por estratégia
func printResultsTable(results *metrics.SimulationResults) {
	fmt.Println("\n=== TABELA DE RESULTADOS (MÉDIAS) ===")

	// Calcula médias por estratégia
	strategyData := make(map[string]struct {
		totalThroughput   float64
		totalResponseTime float64
		count             int
	})

	for _, test := range results.Results {
		for _, lbTest := range test.LoadBalancerTests {
			data := strategyData[lbTest.Strategy]
			data.totalThroughput += lbTest.Metrics.Throughput
			data.totalResponseTime += float64(lbTest.Metrics.AvgResponseTime.Nanoseconds()) / 1e6
			data.count++
			strategyData[lbTest.Strategy] = data
		}
	}

	fmt.Println("+" + strings.Repeat("-", 62) + "+")
	fmt.Printf("| %-15s | %-15s | %-15s |\n", "Estratégia", "Throughput (req/s)", "Tempo Resp (ms)")
	fmt.Println("+" + strings.Repeat("-", 62) + "+")

	// Ordena estratégias para exibição consistente
	strategies := []string{"Random", "RoundRobin", "ShortestQueue"}
	for _, strategy := range strategies {
		if data, exists := strategyData[strategy]; exists {
			avgThroughput := data.totalThroughput / float64(data.count)
			avgResponseTime := data.totalResponseTime / float64(data.count)
			fmt.Printf("| %-15s | %-15.2f | %-15.2f |\n",
				strategy, avgThroughput, avgResponseTime)
		}
	}

	fmt.Println("+" + strings.Repeat("-", 62) + "+")
	fmt.Println("📊 Execute 'python3 scripts/generate_plots.py' para gráficos e tabelas detalhadas")
}
