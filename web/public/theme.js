// Aplica o tema salvo antes da primeira pintura, para a tela não piscar.
try {
  const theme = localStorage.getItem("ct-tema");
  if (theme) document.documentElement.dataset.tema = theme;
} catch {}
