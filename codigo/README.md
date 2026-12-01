# T2 — Processamento paralelo com MPI

Este repositório contém a multiplicação de matrizes quadradas `C = A × B` em duas versões Go: sequencial e paralela com MPI. A dimensão padrão é `N = 5000`.

## Ambiente no Atlântica

Use Go e OpenMPI configurados para o cluster. Antes de compilar a versão paralela, configure o ambiente na sessão atual:

```bash
cd ~/lad-go-mpi
source setup.sh
```

A versão paralela usa `github.com/mvneves/gompi` (`v0.4.0`), declarado em `paralelo/go.mod`.

## Compilação

Na mesma sessão em que o ambiente MPI foi configurado, compile cada módulo a partir da pasta correspondente:

```bash
cd ~/T2_fppd/sequencial
go build -o sequencial .

cd ~/T2_fppd/paralelo
go build -o paralelo .
```

A configuração do OpenMPI feita com `source setup.sh` precisa permanecer ativa no mesmo terminal até a compilação da versão paralela.

## Teste de correção

O teste pequeno compara a versão sequencial com a paralela para `N = 10` e três processos, incluindo uma divisão de linhas não uniforme:

```bash
cd ~/T2_fppd/paralelo
sbatch teste.job
```

O checksum e os quatro valores de verificação das duas versões devem coincidir. O teste é apenas para correção; seus tempos não são usados nas medições.

## Medições

Todas as medições devem ser executadas por jobs batch exclusivos no Atlântica. Não execute os binários para medir no frontend ou em uma alocação interativa. Cada script de medição executa dez repetições com `N = 5000` e registra o início, o identificador do job, os nós e o fim.

Referência sequencial:

```bash
cd ~/T2_fppd/sequencial
sbatch sequencial.job
```

Medições paralelas — submeta o script da configuração desejada a partir da pasta `paralelo`:

```bash
cd ~/T2_fppd/paralelo
sbatch medir-1x2.job
```

Os scripts disponíveis são:

| Script | Nós × processos por nó | Processos MPI |
|---|---:|---:|
| `medir-1x2.job` | 1 × 2 | 2 |
| `medir-1x4.job` | 1 × 4 | 4 |
| `medir-1x6.job` | 1 × 6 | 6 |
| `medir-1x8.job` | 1 × 8 | 8 |
| `medir-2x8.job` | 2 × 8 | 16 |
| `medir-4x8.job` | 4 × 8 | 32 |
| `medir-2x4.job` | 2 × 4 | 8 |
| `medir-4x2.job` | 4 × 2 | 8 |
| `medir-1x16.job` | 1 × 16 | 16 |
| `medir-1x32.job` | 1 × 32 | 32 |

A configuração `1 × 8` é compartilhada pelas séries de escalabilidade, rede e processos por núcleo; execute-a uma vez só. Para reduzir interferência na rede compartilhada, submeta um job de medição por vez.

Na configuração `1 × 32`, o Slurm reserva 16 tarefas no único nó e o OpenMPI inicia 32 processos com oversubscription. O script usa `mpirun --oversubscribe -np 32 ./paralelo`.

Os arquivos de saída são nomeados pelo Slurm como `<nome-do-job>.<número-do-job>.out`. Preserve os `.out` das medições sem edição.
