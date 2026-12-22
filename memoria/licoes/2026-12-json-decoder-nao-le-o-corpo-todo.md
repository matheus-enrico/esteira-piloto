# json.Decoder não lê o corpo todo

**Erro:** na #27, `json.NewDecoder(http.MaxBytesReader(...)).Decode(&v)` aceitava corpo acima de 16 KB (JSON curto seguido de espaços) e corpo com lixo ou um segundo JSON depois do primeiro.

**Causa:** o `Decode` para no fim do primeiro valor JSON. O resto do corpo nunca é lido, então o limite do `MaxBytesReader` não chega a valer e o lixo passa.

**Como evitar:** leia o corpo inteiro com `io.ReadAll(http.MaxBytesReader(...))` (erro `*http.MaxBytesError` vira 413) e só depois `json.Unmarshal`, que recusa o que vier depois do primeiro valor. Teste sempre: corpo acima do limite com espaços no fim, e dois JSONs no mesmo corpo.

Ligada a [[go]] (padrão "corpo de pedido tem tamanho máximo").
