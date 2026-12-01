// Multiplicação de matrizes: versão sequencial (referência para o speedup).
//
// Uso: ./sequencial [-n 5000]
//
// As funções geraMatrizes, multiplica e verifica devem ser usadas na versão
// paralela SEM ALTERAÇÃO: as medições só são comparáveis se as duas versões
// usarem exatamente o mesmo código de geração e de cálculo.
package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"time"
	mpi "github.com/mvneves/gompi"
)

// Semente fixa: as duas versões geram as mesmas matrizes.
const semente = 42

func main() {
	n := flag.Int("n", 5000, "dimensão das matrizes")
	flag.Parse()

	mpi.Init()
	defer mpi.Finalize()

	world := mpi.NewComm(true)
	rank := world.GetRank()
	size := world.GetSize()

	inicio := time.Now()

	var A, B []float64
	if rank == 0 {
		A, B = geraMatrizes(*n)
	}
	tGeracao := time.Since(inicio)

	inicioDistribuicao := time.Now()

	if rank == 0 {
		for destino := 1; destino < size; destino++ {
			world.Send(B, destino, 0)
		}
	} else {
		B = make([]float64, (*n)*(*n))
		world.Recv(&B, 0, 0)
	}

	base := *n / size
	resto := *n % size

	linhasLocais := base
	if rank < resto {
		linhasLocais++
	}

	inicioLinha := rank * base
	if rank < resto {
		inicioLinha += rank
	} else {
		inicioLinha += resto
	}

	var ALocal []float64

	if rank == 0 {
		ALocal = A[inicioLinha*(*n) : (inicioLinha+linhasLocais)*(*n)]

		for destino := 1; destino < size; destino++ {
			linhasDestino := base
			if destino < resto {
				linhasDestino++
			}

			inicioDestino := destino * base
			if destino < resto {
				inicioDestino += destino
			} else {
				inicioDestino += resto
			}

			parte := A[inicioDestino*(*n) : (inicioDestino+linhasDestino)*(*n)]
			world.Send(parte, destino, 1)
		}
	} else {
		ALocal = make([]float64, linhasLocais*(*n))
		world.Recv(&ALocal, 0, 1)
	}

	tDistribuicao := time.Since(inicioDistribuicao)

	CLocal := make([]float64, linhasLocais*(*n))

	inicioCalculo := time.Now()
	multiplica(ALocal, B, CLocal, *n)
	tCalculo := time.Since(inicioCalculo)

	if rank == 0 {
		C := make([]float64, (*n)*(*n))
		copiaInicio := inicioLinha * (*n)
		copy(C[copiaInicio:copiaInicio+len(CLocal)], CLocal)

		distribuicoes := make([]int, size)
		calculos := make([]int, size)
		distribuicoes[0] = int(tDistribuicao.Nanoseconds())
		calculos[0] = int(tCalculo.Nanoseconds())

		inicioColeta := time.Now()

		for origem := 1; origem < size; origem++ {
			linhasOrigem := base
			if origem < resto {
				linhasOrigem++
			}

			inicioOrigem := origem * base
			if origem < resto {
				inicioOrigem += origem
			} else {
				inicioOrigem += resto
			}

			parte := make([]float64, linhasOrigem*(*n))
			world.Recv(&parte, origem, 2)

			inicioC := inicioOrigem * (*n)
			copy(C[inicioC:inicioC+len(parte)], parte)

			tempos := make([]int, 2)
			world.Recv(&tempos, origem, 3)
			distribuicoes[origem] = tempos[0]
			calculos[origem] = tempos[1]
		}

		tColeta := time.Since(inicioColeta)
		tTotal := time.Since(inicio)

		host, _ := os.Hostname()
		fmt.Printf("Paralela MPI: N=%d, processos=%d, host=%s\n", *n, size, host)
		fmt.Printf("Tempo de geração: %.3f s\n", tGeracao.Seconds())
		fmt.Printf("Tempo de coleta:  %.3f s\n", tColeta.Seconds())
		fmt.Printf("Tempo total:      %.3f s\n", tTotal.Seconds())

		fmt.Println("Tempos por processo:")
		for processo := 0; processo < size; processo++ {
			tDist := time.Duration(distribuicoes[processo])
			tCalc := time.Duration(calculos[processo])
			fmt.Printf("  rank %d: distribuição %.3f s; cálculo %.3f s\n",
				processo, tDist.Seconds(), tCalc.Seconds())
		}

		verifica(C, *n)
	} else {
		world.Send(CLocal, 0, 2)
		world.Send(
			[]int{int(tDistribuicao.Nanoseconds()), int(tCalculo.Nanoseconds())},
			0,
			3,
		)
	}
}

// geraMatrizes devolve as matrizes A e B, de dimensão n×n, guardadas em
// slices unidimensionais linha a linha: o elemento [i][j] fica na posição i*n + j.
func geraMatrizes(n int) (A, B []float64) {
	rng := rand.New(rand.NewSource(semente))
	A = make([]float64, n*n)
	B = make([]float64, n*n)
	for i := range A {
		A[i] = rng.Float64()
	}
	for i := range B {
		B[i] = rng.Float64()
	}
	return A, B
}

// multiplica calcula C = A × B para um bloco de linhas de A.
// A e C têm o mesmo número de linhas (len(A)/n); B é a matriz n×n inteira.
//
// Os laços estão na ordem i-k-j: o laço interno percorre uma linha de B e
// uma linha de C, posições contíguas na memória, o que aproveita a cache.
func multiplica(A, B, C []float64, n int) {
	linhas := len(A) / n
	for i := 0; i < linhas; i++ {
		ci := C[i*n : (i+1)*n]
		for j := range ci {
			ci[j] = 0
		}
		for k := 0; k < n; k++ {
			a := A[i*n+k]
			bk := B[k*n : (k+1)*n]
			for j := range ci {
				ci[j] += a * bk[j]
			}
		}
	}
}

// verifica imprime os quatro cantos de C e a soma de todos os elementos.
// A saída deve ser idêntica nas versões sequencial e paralela.
func verifica(C []float64, n int) {
	fmt.Println("Verificação:")
	fmt.Printf("  C[0][0]     = %.15f\n", C[0])
	fmt.Printf("  C[0][N-1]   = %.15f\n", C[n-1])
	fmt.Printf("  C[N-1][0]   = %.15f\n", C[(n-1)*n])
	fmt.Printf("  C[N-1][N-1] = %.15f\n", C[(n-1)*n+n-1])
	soma := 0.0
	for _, v := range C {
		soma += v
	}
	fmt.Printf("  Checksum    = %.15f\n", soma)
}
