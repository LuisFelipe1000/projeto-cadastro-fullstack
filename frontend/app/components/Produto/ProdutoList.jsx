import Price from '../common/Price';

export default function ProdutoList({ produtos }) {
  return (
    <ul className="lista-itens">
      {produtos.map(p => (
        <li key={p.id}>{p.nome} - <Price value={p.preco} /></li>
      ))}
    </ul>
  );
}
