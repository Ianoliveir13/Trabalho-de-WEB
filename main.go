package main

//Bibiotecas usadas
import (
	"embed"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"
)

var arquivosWeb embed.FS
//Definição da estrutura de dados para representar uma tarefa
type Tarefa struct {
	ID     int    `json:"id"`
	Titulo string `json:"titulo"`
	Feita  bool   `json:"feita"`
}
//Variáveis globais
var (
	mu        sync.Mutex
	tarefas   = []Tarefa{{1, "Estudar Go", false}, {2, "Criar app Flutter", false}}
	proximoID = 3
)
//Funções para salvar e carregar tarefas do disco
func salvarEmDisco() {
	dados, _ := json.MarshalIndent(tarefas, "", "  ")
	_ = os.WriteFile("tarefas.json", dados, 0644)
}
//Função para carregar tarefas do disco
func carregarDoDisco() {
	dados, err := os.ReadFile("tarefas.json")
	if err != nil {
		return
	}
	if json.Unmarshal(dados, &tarefas) == nil && len(tarefas) > 0 {
		proximoID = tarefas[len(tarefas)-1].ID + 1
	}
}
//Todas as requisições passam por esse middleware, que adiciona cabeçalhos CORS
func middlewares(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%v)", r.Method, r.URL.Path, time.Since(inicio))
	})
}
//Funções para lidar com as requisições HTTP
func listarTarefas(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tarefas)
}
//Função para criar uma nova tarefa
func criarTarefa(w http.ResponseWriter, r *http.Request) {
	var t Tarefa
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil || t.Titulo == "" {
		http.Error(w, "JSON inválido ou título vazio", http.StatusBadRequest)
		return
	}
	mu.Lock()
	t.ID = proximoID
	proximoID++
	tarefas = append(tarefas, t)
	salvarEmDisco()
	mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(t)
}
//Função para alternar o status de uma tarefa (feita/não feita)
func alternarTarefa(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	for i := range tarefas {
		if tarefas[i].ID == id {
			tarefas[i].Feita = !tarefas[i].Feita
			salvarEmDisco()
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(tarefas[i])
			return
		}
	}
	http.Error(w, "Tarefa não encontrada", http.StatusNotFound)
}
//Função para remover uma tarefa
func removerTarefa(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	for i, t := range tarefas {
		if t.ID == id {
			tarefas = append(tarefas[:i], tarefas[i+1:]...)
			salvarEmDisco()
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	http.Error(w, "Tarefa não encontrada", http.StatusNotFound)
}
//Função principal que inicia o servidor HTTP
func main() {
	carregarDoDisco()
	mux := http.NewServeMux()
	staticServer := http.FileServerFS(arquivosWeb)

	// Frontend Web 
	mux.Handle("GET /{$}", staticServer)
	mux.Handle("GET /style.css", staticServer)

	// Endpoints REST JSON 
	mux.HandleFunc("GET /tarefas", listarTarefas)
	mux.HandleFunc("POST /tarefas", criarTarefa)
	mux.HandleFunc("PATCH /tarefas/{id}", alternarTarefa)
	mux.HandleFunc("DELETE /tarefas/{id}", removerTarefa)

	log.Println("Painel Web: http://localhost:8081/")
	log.Println("API JSON:   http://localhost:8081/tarefas")
	log.Fatal(http.ListenAndServe(":8081", middlewares(mux)))
}
