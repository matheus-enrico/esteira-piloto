# shellcheck shell=bash disable=SC2034
# Ruby on Rails, só API. Veja em scripts/partes.sh o que é cada item.
FERRAMENTAS="ruby@4.0.10"
FONTES='\.rb$'
TESTES='/(test|config|bin)/'
CPD=ruby
TRAVA=Gemfile.lock
PROTEGIDOS=".rubocop.yml"
export BUNDLE_PATH=vendor/bundle BUNDLE_FROZEN=true
preparar() { bundle install --quiet; }
verificar() { bundle exec rubocop && RAILS_ENV=test bundle exec rails test; }
cobertura() { jq -r '.result.line * 100 | floor' coverage/.last_run.json; }
construir() { :; }
subir() { RAILS_ENV=development bundle exec puma -b "tcp://0.0.0.0:$1"; }
