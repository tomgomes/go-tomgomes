package wellbras

// LinearSearch realiza uma busca linear em uma slice (fatia) de inteiros.
//
// Parâmetros:
//   - lst: A slice (fatia) de inteiros onde será feita a busca.
//   - numero: O valor inteiro a ser procurado.
//
// Retorno:
//   - int: O índice onde o valor foi encontrado (ou -1 se não encontrado).
//   - bool: true se o valor foi encontrado, false caso contrário.
func LinearSearch(lst []int, numero int) (int, bool) {
	for i := 0; i < len(lst); i++ {
		if lst[i] == numero {
			return i, true
		}
	}
	return -1, false
}