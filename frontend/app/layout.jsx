import './index.css';

export const metadata = {
  title: 'Cadastro App',
  description: 'Aplicação de cadastro com Next.js',
};

export default function RootLayout({ children }) {
  return (
    <html lang="pt-BR">
      <body>{children}</body>
    </html>
  );
}
