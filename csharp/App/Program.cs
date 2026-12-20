var builder = WebApplication.CreateBuilder(args);
var app = builder.Build();

app.MapGet("/saude", () => new { situacao = "ok" });

app.Run();
