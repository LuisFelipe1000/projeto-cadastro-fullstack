"use client";

import { useState, useEffect } from 'react';
import axios from 'axios';
import './style.css';

import PessoaForm from '../../components/Pessoa/PessoaForm';
import PessoaList from '../../components/Pessoa/PessoaList';
import ProdutoForm from '../../components/Produto/ProdutoForm';
import ProdutoList from '../../components/Produto/ProdutoList';

// A URL da API agora vem das variáveis de ambiente
const API_URL = process.env.NEXT_PUBLIC_API_URL;

function App() {
  // Estados para as listas
  const [pessoas, setPessoas] = useState([]);
  const [produtos, setProdutos] = useState([]);
  
  // Estado para a mensagem de erro
  const [errorMessage, setErrorMessage] = useState('');

  // Função para exibir e limpar a mensagem de erro
  const handleError = (message) => {
    setErrorMessage(message);
    setTimeout(() => {
      setErrorMessage('');
    }, 5000); // Limpa a mensagem após 5 segundos
  };

  // Função para buscar os dados iniciais da API
  const fetchData = async () => {
    try {
      const [pessoasRes, produtosRes] = await Promise.all([
        axios.get(`${API_URL}/pessoas`),
        axios.get(`${API_URL}/produtos`)
      ]);
      setPessoas(pessoasRes.data);
      setProdutos(produtosRes.data);
    } catch (error) {
      console.error("Erro ao buscar dados:", error);
      handleError("Não foi possível carregar os dados do servidor. Verifique a conexão com a API.");
    }
  };

  // useEffect para chamar o fetchData() uma vez quando o componente montar
  useEffect(() => {
    if (!API_URL) {
      console.error("A variável de ambiente NEXT_PUBLIC_API_URL não está definida.");
      handleError("A configuração da URL da API não foi encontrada.");
      return;
    }
    fetchData();
  }, []);

  // Função para lidar com o envio do formulário de pessoas
  const handlePessoaSubmit = async (pessoaData) => {
    const res = await axios.post(`${API_URL}/pessoas`, pessoaData);
    setPessoas([...pessoas, res.data]); // Adiciona a nova pessoa à lista
  };

  // Função para lidar com o envio do formulário de produtos
  const handleProdutoSubmit = async (produtoData) => {
    const res = await axios.post(`${API_URL}/produtos`, produtoData);
    setProdutos([...produtos, res.data]); // Adiciona o novo produto à lista
  };

  return (
    <div className="App">
      <h1>Sistema teste de cadastro</h1>
      
      {errorMessage && <div className="error-message">{errorMessage}</div>}

      <div className="container">
        {/* Seção de Pessoas */}
        <div className="section">
          <h2>Pessoas</h2>
          <PessoaForm onPessoaSubmit={handlePessoaSubmit} onError={handleError} />
          <PessoaList pessoas={pessoas} />
        </div>

        {/* Seção de Produtos */}
        <div className="section">
          <h2>Produtos</h2>
          <ProdutoForm onProdutoSubmit={handleProdutoSubmit} onError={handleError} />
          <ProdutoList produtos={produtos} />
        </div>
      </div>
    </div>
  );
}

export default App;
