# shellcheck shell=bash disable=SC2034
# Java com Spring Boot e Maven. Veja em scripts/partes.sh o que é cada item.
FERRAMENTAS="java@temurin-21.0.13.1+2.0.LTS maven@3.9.16"
FONTES='\.java$'
TESTES='/src/test/'
CONTRATO='ContratoTests\.java$'
EVALS='Evals\.java$' # o Maven não roda sozinho classe com este nome
CPD=java
TRAVA=target/bom.json
PROTEGIDOS="regras-pmd.xml src/test/java/com/maenrico/app/ArquiteturaTests.java"
preparar() { :; }
ambiente() {
  local resto=${DATABASE_URL:-}
  [ -z "${KEYCLOAK_ISSUER:-}" ] || export SPRING_SECURITY_OAUTH2_RESOURCESERVER_JWT_ISSUER_URI="$KEYCLOAK_ISSUER"
  [ -n "$resto" ] || return 0
  resto=${resto#*//}
  export SPRING_DATASOURCE_URL="jdbc:${DATABASE_URL%%:*}://${resto#*@}" SPRING_DATASOURCE_USERNAME="${resto%%@*}"
}
verificar() {
  mvn -B -ntp -q verify '-Dsurefire.excludes=**/*ContratoTests.java' && pmd check --no-progress --no-cache -d src/main/java -R regras-pmd.xml -f text
}
contrato() { mvn -B -ntp -q test -Djacoco.skip=true '-Dtest=*ContratoTests'; }
evals() { mvn -B -ntp -q test -Djacoco.skip=true '-Dtest=*Evals'; }
cobertura() { awk -F, 'NR > 1 { f += $8; c += $9 } END { print (f + c) ? int(c * 10000 / (f + c)) : 10000 }' target/site/jacoco/jacoco.csv; }
construir() {
  mvn -B -ntp -q -DskipTests package
  # Uma cópia: o próximo build não derruba a que está no ar.
  cp "$(find target -maxdepth 1 -name '*.jar' ! -name '*-plain.jar' ! -name no-ar.jar | head -1)" target/no-ar.jar.novo
  mv target/no-ar.jar.novo target/no-ar.jar
}
subir() { java -jar target/no-ar.jar "--server.port=$1"; }
# No Spring Boot as versões vêm do pom pai: só o Maven sabe a lista completa.
inventario() { mvn -B -ntp -q org.cyclonedx:cyclonedx-maven-plugin:2.9.3:makeBom -DoutputFormat=json -DoutputName=bom; }
