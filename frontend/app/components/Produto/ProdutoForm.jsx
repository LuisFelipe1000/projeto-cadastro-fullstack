"use client";

import { useState } from 'react';

export default function ProdutoForm({ onProdutoSubmit, onError }) {
  const [nome, setNome] = useState('');
  const [preco, setPreco] = useState('');

  const handleSubmit = async (e) => {
    e.preventDefault();
    try {
      await onProdutoSubmit({ nome, preco: parseFloat(preco) });
      setNome('');
      setPreco('');
    } catch (error) {
      onError("Erro ao cadastrar produto. Verifique o console para mais detalhes.");
      console.error("Erro ao cadastrar produto:", error);
    }
  };

  return (
    <form onSubmit={handleSubmit} className="form-cadastro">
      <input 
        type="text" 
        value={nome} 
        onChange={(e) => setNome(e.target.value)} 
        placeholder="Nome do produto" 
        required 
      />
      <input 
        type="number" 
        step="0.01" 
        value={preco} 
        onChange={(e) => setPreco(e.target.value)} 
        placeholder="Preço" 
        required 
      />
      <button type="submit">Cadastrar Produto</button>
    </form>
  );
}
