export default function PessoaList({ pessoas }) {
  return (
    <ul className="lista-itens">
      {pessoas.map(p => (
        <li key={p.id}>{p.nome} ({p.email})</li>
      ))}
    </ul>
  );
}
