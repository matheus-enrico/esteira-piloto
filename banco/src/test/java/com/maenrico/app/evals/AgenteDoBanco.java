package com.maenrico.app.evals;

import java.util.ArrayList;
import java.util.List;
import java.util.stream.Collectors;

import org.springframework.ai.anthropic.AnthropicChatModel;
import org.springframework.ai.anthropic.AnthropicChatOptions;
import org.springframework.ai.chat.client.ChatClient;
import org.springframework.ai.chat.client.advisor.ToolCallingAdvisor;
import org.springframework.ai.mcp.SyncMcpToolCallback;
import org.springframework.ai.model.tool.ToolCallingManager;
import org.springframework.ai.tool.ToolCallback;
import org.springframework.ai.tool.definition.ToolDefinition;

import io.micrometer.observation.ObservationRegistry;
import io.modelcontextprotocol.client.McpSyncClient;
import io.modelcontextprotocol.spec.McpSchema.CallToolRequest;
import io.modelcontextprotocol.spec.McpSchema.TextContent;
import io.modelcontextprotocol.spec.McpSchema.Tool;
import tools.jackson.core.type.TypeReference;
import tools.jackson.databind.json.JsonMapper;

/** Um agente pequeno: um modelo da Anthropic com as ferramentas que o servidor MCP oferece a quem está logado. */
final class AgenteDoBanco {

    /** Para um agente perdido não gastar sem fim. Os casos pedem duas. */
    static final int MAXIMO_DE_CHAMADAS = 6;

    private static final String INSTRUCAO = "Você é o assistente do banco e atende a pessoa que está logada. "
            + "Responda em português, em poucas frases, só com o que as ferramentas mostrarem.";

    private static final JsonMapper JSON = new JsonMapper();

    private final AnthropicChatModel modelo;

    /** Onde está o modelo e qual é. */
    record Acesso(String endereco, String chave, String modelo) {
    }

    record Chamada(String ferramenta, String dados, String resultado) {
    }

    record Resposta(String texto, List<Chamada> chamadas, int tokensEntrada, int tokensSaida) {
    }

    AgenteDoBanco(Acesso acesso) {
        this.modelo = AnthropicChatModel.builder().options(AnthropicChatOptions.builder()
                .baseUrl(acesso.endereco()).apiKey(acesso.chave()).model(acesso.modelo()).build()).build();
    }

    Resposta responde(String pergunta, McpSyncClient servidor) {
        List<Chamada> chamadas = new ArrayList<>();
        List<ToolCallback> ferramentas = servidor.listTools().tools().stream()
                .<ToolCallback>map(ferramenta -> new FerramentaAnotada(servidor, ferramenta, chamadas)).toList();
        var limite = ToolCallingAdvisor.builder()
                .toolCallingManager(ToolCallingManager.builder().maxTotalToolCalls(MAXIMO_DE_CHAMADAS).build());
        var resposta = ChatClient.builder(modelo, ObservationRegistry.NOOP, null, null, limite).build()
                .prompt().system(INSTRUCAO).user(pergunta).toolCallbacks(ferramentas).call().chatResponse();
        var uso = resposta.getMetadata().getUsage();
        String texto = resposta.getResult().getOutput().getText();
        return new Resposta(texto == null ? "" : texto, List.copyOf(chamadas), uso.getPromptTokens(),
                uso.getCompletionTokens());
    }

    /**
     * Chama a ferramenta e anota o que foi e o que voltou. A recusa do servidor volta ao modelo, como voltaria a
     * qualquer agente. Já a falha de rede sobe e derruba a medição: a ferramenta pronta do Spring AI entrega as duas
     * ao modelo, e o servidor fora do ar contaria como erro dele.
     */
    private record FerramentaAnotada(McpSyncClient servidor, Tool ferramenta, List<Chamada> chamadas)
            implements ToolCallback {

        @Override
        public ToolDefinition getToolDefinition() {
            return SyncMcpToolCallback.builder().mcpClient(servidor).tool(ferramenta).build().getToolDefinition();
        }

        @Override
        public String call(String dados) {
            var resposta = servidor.callTool(CallToolRequest.builder(ferramenta.name())
                    .arguments(JSON.readValue(dados, new TypeReference<>() {
                    })).build());
            String resultado = resposta.content().stream().filter(TextContent.class::isInstance)
                    .map(parte -> ((TextContent) parte).text()).collect(Collectors.joining("\n"));
            chamadas.add(new Chamada(ferramenta.name(), dados, resultado));
            return resultado;
        }
    }
}
