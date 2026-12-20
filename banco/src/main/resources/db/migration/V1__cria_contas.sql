CREATE TABLE contas (
    id     BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    numero VARCHAR(20)    NOT NULL UNIQUE,
    -- O "sub" do token de quem é a conta.
    dono   VARCHAR(255)   NOT NULL,
    tipo   VARCHAR(20)    NOT NULL CHECK (tipo IN ('CORRENTE', 'POUPANCA')),
    saldo  NUMERIC(15, 2) NOT NULL
);

CREATE INDEX contas_dono ON contas (dono);
