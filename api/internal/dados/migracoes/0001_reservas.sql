-- +goose Up
CREATE EXTENSION IF NOT EXISTS btree_gist;

CREATE TABLE salas (nome text PRIMARY KEY);
INSERT INTO salas (nome) VALUES ('azul'), ('verde'), ('amarela');

-- Os CHECKs repetem as regras de negocio: são o reforço, caso um pedido escape da validação.
CREATE TABLE reservas (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    sala text NOT NULL CONSTRAINT reservas_sala_fkey REFERENCES salas,
    pessoa text NOT NULL CONSTRAINT reservas_pessoa_formato CHECK (pessoa ~ '^[a-z0-9-]{1,40}$'),
    periodo tstzrange NOT NULL,
    CONSTRAINT reservas_sem_sobreposicao EXCLUDE USING gist (sala WITH =, periodo WITH &&),
    CONSTRAINT reservas_periodo_meio_aberto
        CHECK (lower_inc(periodo) AND NOT upper_inc(periodo) AND NOT isempty(periodo)
               AND NOT lower_inf(periodo) AND NOT upper_inf(periodo)),
    CONSTRAINT reservas_duracao
        CHECK (upper(periodo) - lower(periodo) BETWEEN interval '15 minutes' AND interval '4 hours'),
    -- Nova York tem deslocamento de horas inteiras, então a grade de 15 min vale no tempo absoluto.
    CONSTRAINT reservas_grade
        CHECK (mod(extract(epoch FROM lower(periodo)), 900) = 0 AND mod(extract(epoch FROM upper(periodo)), 900) = 0),
    CONSTRAINT reservas_horario CHECK (
        (lower(periodo) AT TIME ZONE 'America/New_York')::time >= time '07:00'
        AND upper(periodo) AT TIME ZONE 'America/New_York'
            <= date_trunc('day', lower(periodo) AT TIME ZONE 'America/New_York') + interval '22 hours'
    )
);
CREATE INDEX reservas_pessoa_inicio ON reservas (pessoa, lower(periodo));

-- Sem chave estrangeira para reservas: a chave sobrevive ao cancelamento e guarda a resposta original.
CREATE TABLE chaves (
    pessoa text NOT NULL,
    chave text NOT NULL CONSTRAINT chaves_tamanho CHECK (length(chave) BETWEEN 1 AND 64),
    resumo bytea NOT NULL,
    reserva_id uuid NOT NULL,
    sala text NOT NULL,
    periodo tstzrange NOT NULL,
    PRIMARY KEY (pessoa, chave)
);

-- +goose Down
DROP TABLE chaves;
DROP TABLE reservas;
DROP TABLE salas;
