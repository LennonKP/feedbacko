# Design system

O arquivo `tokens.css` é a fonte única de verdade visual. Ele expõe tokens
semânticos no formato esperado pelo Tailwind 4 e pelas primitivas do Shadcn.

- Superfícies: `bg-background`, `bg-card`, `bg-popover`, `bg-secondary`.
- Texto: `text-foreground`, `text-muted-foreground`, `text-primary`.
- Estados: `text-success`, `text-warning`, `text-destructive`.
- Tipos: `font-display`, `font-sans`, `font-serif`, `font-mono`,
  `text-display`, `text-title`, `text-label`.
- Forma: `rounded-sm`, `rounded-md`, `rounded-lg`, `rounded-card`.

Para mudar a identidade do produto, altere os valores em `:root`. Evite cores
de paleta como `violet-900` dentro dos módulos; prefira sempre a intenção
semântica. As variáveis padrão do Shadcn (`--background`, `--primary`,
`--border`, `--ring` etc.) já estão presentes.
