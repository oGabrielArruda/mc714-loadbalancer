#!/usr/bin/env python3
"""
Script para gerar gráficos dos resultados da simulação de load balancers.
"""

import pandas as pd
import matplotlib.pyplot as plt
import seaborn as sns
import numpy as np
import os
import sys

def load_data(data_dir="./data"):
    """Carrega os dados dos arquivos CSV"""
    try:
        summary = pd.read_csv(f"{data_dir}/summary.csv")
        server_metrics = pd.read_csv(f"{data_dir}/server_metrics.csv") 
        graph_data = pd.read_csv(f"{data_dir}/graph_data.csv")
        return summary, server_metrics, graph_data
    except FileNotFoundError as e:
        print(f"Erro ao carregar dados: {e}")
        print("Execute a simulação primeiro com 'go run ./cmd/app'")
        sys.exit(1)

def create_throughput_plots(graph_data, output_dir="./data"):
    """Cria gráficos de throughput vs requisições por segundo"""
    plt.figure(figsize=(12, 8))
    
    # Gráfico principal: Throughput vs Req/s
    plt.subplot(2, 2, 1)
    plt.plot(graph_data['ReqPerSec'], graph_data['Random_Throughput'], 
             marker='o', label='Random', linewidth=2)
    plt.plot(graph_data['ReqPerSec'], graph_data['RoundRobin_Throughput'], 
             marker='s', label='Round Robin', linewidth=2)
    plt.plot(graph_data['ReqPerSec'], graph_data['ShortestQueue_Throughput'], 
             marker='^', label='Shortest Queue', linewidth=2)
    
    plt.xlabel('Requisições por Segundo (Input)')
    plt.ylabel('Throughput (req/s)')
    plt.title('Throughput vs Carga de Entrada')
    plt.legend()
    plt.grid(True, alpha=0.3)
    
    # Gráfico de tempo de resposta
    plt.subplot(2, 2, 2)
    plt.plot(graph_data['ReqPerSec'], graph_data['Random_AvgResponseTime'], 
             marker='o', label='Random', linewidth=2)
    plt.plot(graph_data['ReqPerSec'], graph_data['RoundRobin_AvgResponseTime'], 
             marker='s', label='Round Robin', linewidth=2)
    plt.plot(graph_data['ReqPerSec'], graph_data['ShortestQueue_AvgResponseTime'], 
             marker='^', label='Shortest Queue', linewidth=2)
    
    plt.xlabel('Requisições por Segundo')
    plt.ylabel('Tempo Médio de Resposta (ms)')
    plt.title('Tempo de Resposta vs Carga')
    plt.legend()
    plt.grid(True, alpha=0.3)
    
    # Gráfico de utilização
    plt.subplot(2, 2, 3)
    plt.plot(graph_data['ReqPerSec'], graph_data['Random_Utilization'], 
             marker='o', label='Random', linewidth=2)
    plt.plot(graph_data['ReqPerSec'], graph_data['RoundRobin_Utilization'], 
             marker='s', label='Round Robin', linewidth=2)
    plt.plot(graph_data['ReqPerSec'], graph_data['ShortestQueue_Utilization'], 
             marker='^', label='Shortest Queue', linewidth=2)
    
    plt.xlabel('Requisições por Segundo')
    plt.ylabel('Utilização Média (%)')
    plt.title('Utilização dos Servidores')
    plt.legend()
    plt.grid(True, alpha=0.3)
    
    # Gráfico de eficiência (Throughput / Input)
    plt.subplot(2, 2, 4)
    random_eff = graph_data['Random_Throughput'] / graph_data['ReqPerSec'] * 100
    rr_eff = graph_data['RoundRobin_Throughput'] / graph_data['ReqPerSec'] * 100
    sq_eff = graph_data['ShortestQueue_Throughput'] / graph_data['ReqPerSec'] * 100
    
    plt.plot(graph_data['ReqPerSec'], random_eff, marker='o', label='Random', linewidth=2)
    plt.plot(graph_data['ReqPerSec'], rr_eff, marker='s', label='Round Robin', linewidth=2)
    plt.plot(graph_data['ReqPerSec'], sq_eff, marker='^', label='Shortest Queue', linewidth=2)
    
    plt.xlabel('Requisições por Segundo')
    plt.ylabel('Eficiência (%)')
    plt.title('Eficiência (Throughput/Input)')
    plt.legend()
    plt.grid(True, alpha=0.3)
    
    plt.tight_layout()
    plt.savefig(f"{output_dir}/performance_comparison.png", dpi=300, bbox_inches='tight')
    plt.show()

def create_response_time_plot(graph_data, output_dir="./data"):
    """Cria gráfico específico de Tempo de Resposta vs Requisições por Segundo"""
    plt.figure(figsize=(12, 8))
    
    # Gráfico principal: Tempo de Resposta vs Req/s
    plt.plot(graph_data['ReqPerSec'], graph_data['Random_AvgResponseTime'], 
             marker='o', label='Random', linewidth=3, markersize=8)
    plt.plot(graph_data['ReqPerSec'], graph_data['RoundRobin_AvgResponseTime'], 
             marker='s', label='Round Robin', linewidth=3, markersize=8)
    plt.plot(graph_data['ReqPerSec'], graph_data['ShortestQueue_AvgResponseTime'], 
             marker='^', label='Shortest Queue', linewidth=3, markersize=8)
    
    plt.xlabel('Requisições por Segundo (Input)', fontsize=14)
    plt.ylabel('Tempo Médio de Resposta (ms)', fontsize=14)
    plt.title('Tempo de Resposta vs Carga de Entrada', fontsize=16, fontweight='bold')
    plt.legend(fontsize=12)
    plt.grid(True, alpha=0.3)
    
    # Adiciona anotações para valores interessantes
    max_load = graph_data['ReqPerSec'].max()
    min_load = graph_data['ReqPerSec'].min()
    
    # Anota o ponto de carga máxima
    max_load_data = graph_data[graph_data['ReqPerSec'] == max_load]
    if not max_load_data.empty:
        random_max = max_load_data['Random_AvgResponseTime'].iloc[0]
        rr_max = max_load_data['RoundRobin_AvgResponseTime'].iloc[0]
        sq_max = max_load_data['ShortestQueue_AvgResponseTime'].iloc[0]
        
        plt.annotate(f'{random_max:.1f}ms', 
                    xy=(max_load, random_max), 
                    xytext=(10, 10), textcoords='offset points',
                    fontsize=10, alpha=0.8)
        plt.annotate(f'{rr_max:.1f}ms', 
                    xy=(max_load, rr_max), 
                    xytext=(10, -15), textcoords='offset points',
                    fontsize=10, alpha=0.8)
        plt.annotate(f'{sq_max:.1f}ms', 
                    xy=(max_load, sq_max), 
                    xytext=(10, -30), textcoords='offset points',
                    fontsize=10, alpha=0.8)
    
    plt.tight_layout()
    plt.savefig(f"{output_dir}/response_time_comparison.png", dpi=300, bbox_inches='tight')
    plt.show()

def create_wait_time_plots(summary, output_dir="./data"):
    """Cria gráficos específicos para análise de tempo de espera (WaitTime)"""
    
    # Prepara os dados por estratégia
    strategies = ['Random', 'RoundRobin', 'ShortestQueue']
    strategy_data = {}
    
    for strategy in strategies:
        strategy_summary = summary[summary['Strategy'] == strategy].sort_values('ReqPerSec')
        strategy_data[strategy] = strategy_summary
    
    # Cria figura com múltiplos subplots
    fig, ((ax1, ax2), (ax3, ax4)) = plt.subplots(2, 2, figsize=(16, 12))
    
    # 1. WaitTime vs ReqPerSec (similar ao response time)
    ax1.set_title('Tempo de Espera vs Carga de Entrada', fontsize=14, fontweight='bold')
    for strategy in strategies:
        data = strategy_data[strategy]
        marker = 'o' if strategy == 'Random' else ('s' if strategy == 'RoundRobin' else '^')
        ax1.plot(data['ReqPerSec'], data['AvgWaitTime_ms'], 
                marker=marker, label=strategy, linewidth=3, markersize=8)
    
    ax1.set_xlabel('Requisições por Segundo')
    ax1.set_ylabel('Tempo Médio de Espera (ms)')
    ax1.legend()
    ax1.grid(True, alpha=0.3)
    
    # 2. Comparação WaitTime vs ResponseTime
    ax2.set_title('Tempo de Espera vs Tempo de Resposta', fontsize=14, fontweight='bold')
    colors = ['#1f77b4', '#ff7f0e', '#2ca02c']  # Azul, Laranja, Verde
    
    for i, strategy in enumerate(strategies):
        data = strategy_data[strategy]
        ax2.scatter(data['AvgWaitTime_ms'], data['AvgResponseTime_ms'], 
                   label=strategy, alpha=0.7, s=60, color=colors[i])
        
        # Linha de tendência
        z = np.polyfit(data['AvgWaitTime_ms'], data['AvgResponseTime_ms'], 1)
        p = np.poly1d(z)
        ax2.plot(data['AvgWaitTime_ms'], p(data['AvgWaitTime_ms']), 
                "--", alpha=0.8, color=colors[i])
    
    ax2.set_xlabel('Tempo Médio de Espera (ms)')
    ax2.set_ylabel('Tempo Médio de Resposta (ms)')
    ax2.legend()
    ax2.grid(True, alpha=0.3)
    
    # 3. Crescimento do WaitTime (escala logarítmica)
    ax3.set_title('Crescimento do Tempo de Espera (Escala Log)', fontsize=14, fontweight='bold')
    for strategy in strategies:
        data = strategy_data[strategy]
        # Adiciona 0.01 para evitar log(0)
        wait_times = data['AvgWaitTime_ms'] + 0.01
        marker = 'o' if strategy == 'Random' else ('s' if strategy == 'RoundRobin' else '^')
        ax3.semilogy(data['ReqPerSec'], wait_times, 
                    marker=marker, label=strategy, linewidth=3, markersize=8)
    
    ax3.set_xlabel('Requisições por Segundo')
    ax3.set_ylabel('Tempo Médio de Espera (ms) - Log Scale')
    ax3.legend()
    ax3.grid(True, alpha=0.3)
    
    # 4. Razão WaitTime/ResponseTime (eficiência)
    ax4.set_title('Eficiência: Razão Espera/Resposta', fontsize=14, fontweight='bold')
    for strategy in strategies:
        data = strategy_data[strategy]
        # Calcula razão (percentual do tempo total que é espera)
        wait_ratio = (data['AvgWaitTime_ms'] / data['AvgResponseTime_ms']) * 100
        marker = 'o' if strategy == 'Random' else ('s' if strategy == 'RoundRobin' else '^')
        ax4.plot(data['ReqPerSec'], wait_ratio, 
                marker=marker, label=strategy, linewidth=3, markersize=8)
    
    ax4.set_xlabel('Requisições por Segundo')
    ax4.set_ylabel('Tempo de Espera / Tempo Total (%)')
    ax4.legend()
    ax4.grid(True, alpha=0.3)
    
    # Adiciona anotações interessantes
    # Encontra ponto onde WaitTime começa a crescer significativamente
    for strategy in strategies:
        data = strategy_data[strategy]
        if len(data) > 3:
            # Ponto onde wait time > 1ms (começa a ser significativo)
            significant_wait = data[data['AvgWaitTime_ms'] > 1.0]
            if not significant_wait.empty:
                first_significant = significant_wait.iloc[0]
                ax1.annotate(f'{strategy}\n{first_significant["ReqPerSec"]} req/s', 
                           xy=(first_significant['ReqPerSec'], first_significant['AvgWaitTime_ms']),
                           xytext=(10, 10), textcoords='offset points',
                           fontsize=9, alpha=0.8,
                           bbox=dict(boxstyle='round,pad=0.3', facecolor='yellow', alpha=0.5))
    
    plt.tight_layout()
    plt.savefig(f"{output_dir}/wait_time_analysis.png", dpi=300, bbox_inches='tight')
    plt.show()

def create_server_analysis(server_metrics, output_dir="./data"):
    """Cria análise detalhada dos servidores"""
    plt.figure(figsize=(15, 10))
    
    # Distribuição de carga por servidor
    plt.subplot(2, 3, 1)
    sns.boxplot(data=server_metrics, x='Strategy', y='RequestsServed')
    plt.title('Distribuição de Requisições por Servidor')
    plt.xticks(rotation=45)
    
    # Utilização por servidor
    plt.subplot(2, 3, 2)
    sns.boxplot(data=server_metrics, x='Strategy', y='Utilization')
    plt.title('Utilização por Servidor (%)')
    plt.xticks(rotation=45)
    
    # Tamanho máximo da fila
    plt.subplot(2, 3, 3)
    sns.boxplot(data=server_metrics, x='Strategy', y='MaxQueueSize')
    plt.title('Tamanho Máximo da Fila')
    plt.xticks(rotation=45)
    
    # Análise por carga
    high_load = server_metrics[server_metrics['ReqPerSec'] >= 50]
    
    plt.subplot(2, 3, 4)
    if not high_load.empty:
        pivot_requests = high_load.pivot_table(
            values='RequestsServed', index='ReqPerSec', columns='Strategy', aggfunc='mean'
        )
        for strategy in pivot_requests.columns:
            plt.plot(pivot_requests.index, pivot_requests[strategy], 
                    marker='o', label=strategy, linewidth=2)
        plt.xlabel('Requisições por Segundo')
        plt.ylabel('Requisições Servidas (média)')
        plt.title('Requisições Servidas - Alta Carga')
        plt.legend()
        plt.grid(True, alpha=0.3)
    
    plt.subplot(2, 3, 5)
    if not high_load.empty:
        pivot_util = high_load.pivot_table(
            values='Utilization', index='ReqPerSec', columns='Strategy', aggfunc='mean'
        )
        for strategy in pivot_util.columns:
            plt.plot(pivot_util.index, pivot_util[strategy], 
                    marker='o', label=strategy, linewidth=2)
        plt.xlabel('Requisições por Segundo')
        plt.ylabel('Utilização Média (%)')
        plt.title('Utilização - Alta Carga')
        plt.legend()
        plt.grid(True, alpha=0.3)
    
    # Distribuição de carga entre servidores
    plt.subplot(2, 3, 6)
    for strategy in server_metrics['Strategy'].unique():
        strategy_data = server_metrics[server_metrics['Strategy'] == strategy]
        server_loads = strategy_data.groupby('ServerID')['RequestsServed'].sum()
        plt.bar(server_loads.index + len(server_loads) * 0.25 * 
               list(server_metrics['Strategy'].unique()).index(strategy), 
               server_loads.values, 
               width=0.25, label=strategy, alpha=0.8)
    
    plt.xlabel('ID do Servidor')
    plt.ylabel('Total de Requisições Servidas')
    plt.title('Distribuição Total por Servidor')
    plt.legend()
    
    plt.tight_layout()
    plt.savefig(f"{output_dir}/server_analysis.png", dpi=300, bbox_inches='tight')
    plt.show()

def create_summary_table(summary, output_dir="./data"):
    """Cria tabela resumo com estatísticas principais"""
    # Agrupa por estratégia
    strategy_stats = summary.groupby('Strategy').agg({
        'Throughput': ['mean', 'std', 'max'],
        'AvgResponseTime_ms': ['mean', 'std', 'min'],
        'CompletionRate': ['mean', 'min']
    }).round(2)
    
    print("\n=== ESTATÍSTICAS POR ESTRATÉGIA ===")
    print(strategy_stats)
    
    # Salva em CSV
    strategy_stats.to_csv(f"{output_dir}/strategy_statistics.csv")
    
    # Cria tabela resumo completa (5 colunas)
    create_results_table(summary, server_metrics, output_dir)
    
    # Análise de picos de carga
    high_load_summary = summary[summary['ReqPerSec'] >= 30]  # Ajustado para nova faixa
    if not high_load_summary.empty:
        print("\n=== DESEMPENHO EM ALTA CARGA (≥30 req/s) ===")
        high_load_stats = high_load_summary.groupby('Strategy').agg({
            'Throughput': 'mean',
            'AvgResponseTime_ms': 'mean',
            'CompletionRate': 'mean'
        }).round(2)
        print(high_load_stats)

def create_results_table(summary, server_metrics, output_dir="./data"):
    """Cria tabela resumo completa com 5 colunas"""
    
    # Calcula médias por estratégia do summary
    results_table = summary.groupby('Strategy').agg({
        'Throughput': 'mean',
        'AvgResponseTime_ms': 'mean',
        'TotalRequests': 'sum',
        'CompletedRequests': 'sum'
    }).round(2)
    
    # Calcula utilização média por estratégia dos server_metrics
    utilization_by_strategy = server_metrics.groupby('Strategy')['Utilization'].mean().round(2)
    
    # Combina os dados
    results_table['Utilization'] = results_table.index.map(utilization_by_strategy)
    
    # Renomeia colunas
    results_table.columns = [
        'Throughput Médio (req/s)', 
        'Tempo Resposta Médio (ms)', 
        'Total Requisições',
        'Requisições Completadas',
        'Utilização Média (%)'
    ]
    
    # Ordena por throughput (decrescente)
    results_table = results_table.sort_values('Throughput Médio (req/s)', ascending=False)
    
    print("\n=== TABELA COMPLETA DE RESULTADOS ===")
    print("+" + "-"*100 + "+")
    header = f"| {'Estratégia':<13} | {'Total Req':<9} | {'Throughput':<11} | {'Tempo Resp':<11} | {'Utilização':<11} |"
    print(header)
    print(f"| {'':<13} | {'':<9} | {'(req/s)':<11} | {'(ms)':<11} | {'(%)':<11} |")
    print("+" + "-"*100 + "+")
    
    for strategy, row in results_table.iterrows():
        total_req = int(row['Total Requisições'])
        throughput = row['Throughput Médio (req/s)']
        response_time = row['Tempo Resposta Médio (ms)']
        utilization = row['Utilização Média (%)']
        
        print(f"| {strategy:<13} | {total_req:<9} | {throughput:<11.2f} | {response_time:<11.2f} | {utilization:<11.2f} |")
    
    print("+" + "-"*100 + "+")
    
    # Salva tabela completa em arquivo texto formatado
    with open(f"{output_dir}/results_complete_table.txt", 'w') as f:
        f.write("TABELA COMPLETA DE RESULTADOS - SIMULAÇÃO LOAD BALANCERS\n")
        f.write("=" * 80 + "\n\n")
        
        f.write(f"{'Estratégia':<15} | {'Total Req':<10} | {'Throughput':<12} | {'Tempo Resp':<12} | {'Utilização':<12}\n")
        f.write(f"{'':<15} | {'':<10} | {'(req/s)':<12} | {'(ms)':<12} | {'(%)':<12}\n")
        f.write("-" * 80 + "\n")
        
        for strategy, row in results_table.iterrows():
            total_req = int(row['Total Requisições'])
            throughput = row['Throughput Médio (req/s)']
            response_time = row['Tempo Resposta Médio (ms)']
            utilization = row['Utilização Média (%)']
            
            f.write(f"{strategy:<15} | {total_req:<10} | {throughput:<12.2f} | {response_time:<12.2f} | {utilization:<12.2f}\n")
        
        f.write("\n" + "=" * 80 + "\n")
        f.write("Descrição das Métricas:\n")
        f.write("- Total Req: Número total de requisições enviadas\n")
        f.write("- Throughput: Requisições completadas por segundo (média)\n")
        f.write("- Tempo Resp: Latência média fim-a-fim em milissegundos\n")
        f.write("- Utilização: Percentual médio de ocupação dos servidores\n")
        f.write("\nObservações:\n")
        f.write("- Valores representam médias de todos os testes executados\n")
        f.write("- Utilização alta indica servidores trabalhando mais intensamente\n")
        f.write("- Menor tempo de resposta indica melhor performance\n")
    
    # Salva tabela simples (3 colunas originais) para compatibilidade
    simple_table = results_table[['Throughput Médio (req/s)', 'Tempo Resposta Médio (ms)']].copy()
    simple_table.to_csv(f"{output_dir}/results_summary_table.csv")
    
    with open(f"{output_dir}/results_table.txt", 'w') as f:
        f.write("TABELA DE RESULTADOS - SIMULAÇÃO LOAD BALANCERS\n")
        f.write("=" * 60 + "\n\n")
        f.write(f"{'Estratégia':<15} | {'Throughput (req/s)':<15} | {'Tempo Resp (ms)':<15}\n")
        f.write("-" * 60 + "\n")
        
        for strategy, row in simple_table.iterrows():
            throughput = row['Throughput Médio (req/s)']
            response_time = row['Tempo Resposta Médio (ms)']
            f.write(f"{strategy:<15} | {throughput:<15.2f} | {response_time:<15.2f}\n")
        
        f.write("\n" + "=" * 60 + "\n")
        f.write("Observações:\n")
        f.write("- Valores representam médias de todos os testes executados\n")
        f.write("- Throughput: requisições completadas por segundo\n")
        f.write("- Tempo de Resposta: latência média fim-a-fim\n")
    
    # Salva tabela completa em CSV
    results_table.to_csv(f"{output_dir}/results_complete_table.csv")
    
    return results_table

def main():
    """Função principal"""
    print("Carregando dados da simulação...")
    
    # Carrega os dados
    summary, server_metrics, graph_data = load_data()
    
    print(f"Dados carregados:")
    print(f"  - {len(summary)} registros no resumo")
    print(f"  - {len(server_metrics)} métricas de servidor")
    print(f"  - {len(graph_data)} pontos para gráficos")
    
    # Cria os gráficos
    print("\nGerando gráficos de performance...")
    create_throughput_plots(graph_data)
    
    print("Gerando gráfico de tempo de resposta...")
    create_response_time_plot(graph_data)
    
    print("Gerando gráficos de tempo de espera...")
    create_wait_time_plots(summary)
    
    print("Gerando análise de servidores...")
    create_server_analysis(server_metrics)
    
    print("Gerando estatísticas...")
    create_summary_table(summary)
    
    print("\nArquivos gerados em ./data/:")
    print("📊 GRÁFICOS:")
    print("  - performance_comparison.png: Comparação geral de performance")
    print("  - response_time_comparison.png: Tempo de resposta vs carga")
    print("  - wait_time_analysis.png: Análise completa do tempo de espera")
    print("  - server_analysis.png: Análise detalhada dos servidores")
    print("📋 TABELAS:")
    print("  - results_complete_table.txt: Tabela completa (5 colunas) para relatório")
    print("  - results_complete_table.csv: Tabela completa em CSV")
    print("  - results_table.txt: Tabela simples (3 colunas)")
    print("  - results_summary_table.csv: Tabela simples em CSV")
    print("  - strategy_statistics.csv: Estatísticas detalhadas")
    print("\n💡 Use results_complete_table.txt para a tabela completa no seu relatório!")
    print("💡 Tabela com: Estratégia | Total Req | Throughput | Tempo Resp | Utilização")

if __name__ == "__main__":
    # Configura estilo dos gráficos
    plt.style.use('seaborn-v0_8')
    sns.set_palette("husl")
    
    main()
