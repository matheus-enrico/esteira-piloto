using System.Net;
using Microsoft.AspNetCore.Mvc.Testing;

namespace Testes;

public class SaudeTestes(WebApplicationFactory<Program> aplicacao) : IClassFixture<WebApplicationFactory<Program>>
{
    [Fact]
    public async Task RespondeQueEstaNoAr()
    {
        using var cliente = aplicacao.CreateClient();

        var resposta = await cliente.GetAsync(new Uri("/saude", UriKind.Relative), TestContext.Current.CancellationToken);

        Assert.Equal(HttpStatusCode.OK, resposta.StatusCode);
        Assert.Equal("""{"situacao":"ok"}""", await resposta.Content.ReadAsStringAsync(TestContext.Current.CancellationToken));
    }
}
