"use client";

import { useState } from 'react';

export default function PessoaForm({ onPessoaSubmit, onError }) {
  const [nome, setNome] = useState('');
  const [email, setEmail] = useState('');

  const handleSubmit = async (e) => {
    e.preventDefault();
    try {
      await onPessoaSubmit({ nome, email });
      setNome('');
      setEmail('');
    } catch (error) {
      onError("Erro ao cadastrar pessoa. Verifique o console para mais detalhes.");
      console.error("Erro ao cadastrar pessoa:", error);
    }
  };

  return (
    <form onSubmit={handleSubmit} className="form-cadastro">
      <input 
        type="text" 
        value={nome} 
        onChange={(e) => setNome(e.target.value)} 
        placeholder="Nome da pessoa" 
        required 
      />
      <input 
        type="email" 
        value={email} 
        onChange={(e) => setEmail(e.target.value)} 
        placeholder="Email" 
        required 
      />
      <button type="submit">Cadastrar Pessoa</button>
    </form>
  );
}
