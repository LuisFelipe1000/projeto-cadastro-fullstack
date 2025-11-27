"use client";

import { useState, useEffect } from 'react';

/**
 * Componente para renderizar o preço apenas no cliente para evitar erros de hidratação.
 */
export default function Price({ value }) {
  const [isClient, setIsClient] = useState(false);

  useEffect(() => {
    setIsClient(true);
  }, []);

  // Durante a renderização no servidor e a primeira renderização no cliente, não mostramos nada
  // para garantir que o HTML seja idêntico. O preço formatado aparece logo em seguida.
  if (!isClient) {
    return null;
  }

  return <>R$ {value.toFixed(2)}</>;
}
