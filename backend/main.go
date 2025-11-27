package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"github.com/rs/cors"
)

// --- ESTRUTURAS DE DADOS ---
type Pessoa struct {
	ID    int    `json:"id"`
	Nome  string `json:"nome"`
	Email string `json:"email"`
}

type Produto struct {
	ID    int     `json:"id"`
	Nome  string  `json:"nome"`
	Preco float64 `json:"preco"`
}

// --- VARIÁVEL GLOBAL PARA O BANCO DE DADOS ---
var db *sql.DB

// --- FUNÇÃO DE SETUP DO BANCO DE DADOS ---
func setupDB() {
	// Carrega as variáveis de ambiente do arquivo .env
	err := godotenv.Load()
	if err != nil {
		log.Println("Aviso: Erro ao carregar o arquivo .env. Usando variáveis de ambiente do sistema se disponíveis.")
	}

	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")

	// Conexão inicial para criar o banco de dados
	initialDSN := fmt.Sprintf("%s:%s@tcp(%s:%s)/", dbUser, dbPassword, dbHost, dbPort)
	initialDb, err := sql.Open("mysql", initialDSN)
	if err != nil {
		log.Fatalf("Erro ao abrir conexão inicial com o MySQL: %v", err)
	}
	defer initialDb.Close()

	_, err = initialDb.Exec("CREATE DATABASE IF NOT EXISTS " + dbName)
	if err != nil {
		log.Fatalf("Erro ao criar o banco de dados: %v", err)
	}

	// Conexão permanente com o banco de dados selecionado
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", dbUser, dbPassword, dbHost, dbPort, dbName)
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Erro ao abrir conexão permanente com o MySQL: %v", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatalf("Erro ao conectar com o MySQL: %v", err)
	}

	// Cria a tabela de pessoas se ela não existir
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS pessoas (
        id INT AUTO_INCREMENT PRIMARY KEY,
        nome VARCHAR(255) NOT NULL,
        email VARCHAR(255) NOT NULL
    )`)
	if err != nil {
		log.Fatalf("Erro ao criar a tabela 'pessoas': %v", err)
	}

	// Cria a tabela de produtos se ela não existir
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS produtos (
        id INT AUTO_INCREMENT PRIMARY KEY,
        nome VARCHAR(255) NOT NULL,
        preco DECIMAL(10, 2) NOT NULL
    )`)
	if err != nil {
		log.Fatalf("Erro ao criar a tabela 'produtos': %v", err)
	}

	fmt.Println("Conexão com o banco de dados MySQL estabelecida e tabelas prontas.")
}

// --- HANDLERS (CONTROLADORES) ---

// GET /api/pessoas
func getPessoas(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, nome, email FROM pessoas")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var pessoasList []Pessoa
	for rows.Next() {
		var p Pessoa
		if err := rows.Scan(&p.ID, &p.Nome, &p.Email); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		pessoasList = append(pessoasList, p)
	}

	if pessoasList == nil {
		pessoasList = make([]Pessoa, 0)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pessoasList)
}

// POST /api/pessoas
func addPessoa(w http.ResponseWriter, r *http.Request) {
	var p Pessoa
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	log.Printf("Recebido para cadastro: Nome=%s, Email=%s", p.Nome, p.Email)

	stmt, err := db.Prepare("INSERT INTO pessoas(nome, email) VALUES(?, ?)")
	if err != nil {
		log.Printf("Erro ao preparar a query: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer stmt.Close()

	res, err := stmt.Exec(p.Nome, p.Email)
	if err != nil {
		log.Printf("Erro ao executar a query: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		log.Printf("Erro ao obter linhas afetadas: %v", err)
	} else {
		log.Printf("Linhas afetadas pela inserção: %d", rowsAffected)
	}

	id, err := res.LastInsertId()
	if err != nil {
		log.Printf("Erro ao obter o LastInsertId: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("Novo ID inserido: %d", id)
	p.ID = int(id)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

// GET /api/produtos
func getProdutos(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, nome, preco FROM produtos")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var produtosList []Produto
	for rows.Next() {
		var p Produto
		if err := rows.Scan(&p.ID, &p.Nome, &p.Preco); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		produtosList = append(produtosList, p)
	}

	if produtosList == nil {
		produtosList = make([]Produto, 0)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(produtosList)
}

// POST /api/produtos
func addProduto(w http.ResponseWriter, r *http.Request) {
	var p Produto
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		log.Printf("Erro ao decodificar JSON do produto: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	log.Printf("Recebido para cadastro de produto: Nome=%s, Preco=%.2f", p.Nome, p.Preco)

	stmt, err := db.Prepare("INSERT INTO produtos(nome, preco) VALUES(?, ?)")
	if err != nil {
		log.Printf("Erro ao preparar a query de produto: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer stmt.Close()

	res, err := stmt.Exec(p.Nome, p.Preco)
	if err != nil {
		log.Printf("Erro ao executar a query de produto: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, err := res.LastInsertId()
	if err != nil {
		log.Printf("Erro ao obter o LastInsertId do produto: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	p.ID = int(id)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

// --- FUNÇÃO PRINCIPAL ---

func main() {
	// Configura a conexão com o banco de dados
	setupDB()

	// Roteador
	r := mux.NewRouter()

	// Rotas
	r.HandleFunc("/api/pessoas", getPessoas).Methods("GET")
	r.HandleFunc("/api/pessoas", addPessoa).Methods("POST")
	r.HandleFunc("/api/produtos", getProdutos).Methods("GET")
	r.HandleFunc("/api/produtos", addProduto).Methods("POST")

	// Configuração do CORS
	c := cors.New(cors.Options{
		// ATENÇÃO: Permitir todas as origens. Usar apenas para desenvolvimento.
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type", "Authorization"},
	})
	handler := c.Handler(r)

	// Iniciar o servidor
	log.Println("Servidor Go rodando na porta 5000")
	log.Fatal(http.ListenAndServe(":5000", handler))
}

