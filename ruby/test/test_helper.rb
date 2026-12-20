require "simplecov"
SimpleCov.start do
  add_filter "/test/"
  add_filter "/config/"
  track_files "app/**/*.rb"
end

ENV["RAILS_ENV"] ||= "test"
require_relative "../config/environment"
require "rails/test_help"
