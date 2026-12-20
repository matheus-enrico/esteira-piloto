# shellcheck shell=bash disable=SC2034
# Next.js com TypeScript. Veja em scripts/partes.sh o que é cada item.
FERRAMENTAS="node@24.18.0"
FONTES='\.(ts|tsx|js|jsx|mjs)$'
TESTES='(\.test\.tsx?$|\.config\.|\.d\.ts$|/testes/)'
CPD=typescript
TRAVA=package-lock.json
PROTEGIDOS="eslint.config.mjs tsconfig.json vitest.config.mts"
export NEXT_TELEMETRY_DISABLED=1
preparar() { npm ci --no-audit --no-fund --loglevel=error; }
verificar() { npx --no-install eslint --max-warnings 0 . && npx --no-install next typegen && npx --no-install tsc --noEmit && npx --no-install vitest run --coverage && npx --no-install next build; }
cobertura() { jq -r '.total.lines | if .total == 0 then 10000 else .pct * 100 | floor end' coverage/coverage-summary.json; }
construir() { npx --no-install next build; }
migrar() { [ ! -d migracoes ] || npx --no-install drizzle-kit migrate; }
subir() { npx --no-install next start --port "$1"; }
