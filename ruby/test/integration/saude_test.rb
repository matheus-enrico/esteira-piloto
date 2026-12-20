require "test_helper"

class SaudeTest < ActionDispatch::IntegrationTest
  test "responde que está no ar" do
    get "/saude"

    assert_response :ok
    assert_equal({ "situacao" => "ok" }, response.parsed_body)
  end
end
