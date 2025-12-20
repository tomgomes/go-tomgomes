package wellbras

import (
	"testing"
)

func TestLinearSearch(t *testing.T) {
	// Definimos a estrutura da nossa tabela de testes
	tests := []struct {
		name           string
		lista          []int
		alvo           int
		esperaIndice   int
		esperaEncontrou bool
	}{
		{"Elemento no meio", []int{10, 20, 30, 40}, 30, 2, true},
		{"Elemento no início", []int{10, 20, 30, 40}, 10, 0, true},
		{"Elemento no fim", []int{10, 20, 30, 40}, 40, 3, true},
		{"Elemento inexistente", []int{10, 20, 30, 40}, 50, -1, false},
		{"Lista vazia", []int{}, 10, -1, false},
	}

	for _, tt := range tests {
		// t.Run permite identificar qual subteste falhou
		t.Run(tt.name, func(t *testing.T) {
			indice, encontrou := LinearSearch(tt.lista, tt.alvo)

			if indice != tt.esperaIndice || encontrou != tt.esperaEncontrou {
				t.Errorf("LinearSearch() no teste '%s': obtive (%d, %v), queria (%d, %v)",
					tt.name, indice, encontrou, tt.esperaIndice, tt.esperaEncontrou)
			}
		})
	}
}