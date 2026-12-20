class SaudeController < ApplicationController
  def mostrar
    render json: { situacao: "ok" }
  end
end
