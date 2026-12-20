-- +goose Up
CREATE TABLE produtos (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    nome VARCHAR(100) NOT NULL,
    quantidade INTEGER NOT NULL CHECK (quantidade BETWEEN 0 AND 1000000)
);

-- +goose Down
DROP TABLE produtos;
