import type { Config } from "./config";

export let validPort = (port: number): boolean => (
  !isNaN(port) &&
  port > 0 && port <= 65535
);

export let validEndpoint = (endpoint: string, config: Config): boolean => {
  let endpointNames = [...config.Endpoints.map(e => e.Name), config.ConfigEndpoint];
  let duplicate = endpointNames.map(e => e == endpoint).filter(v => v == true).length > 1

  return (
    RegExp(/(^[a-z0-9\-]+$)|(\*)/i).test(endpoint) &&
    !duplicate
  )
};

export let validURL = (url: string): boolean => (
  RegExp(
    // /^(http(s)?):\/\/(.*\S.*)$/
    /^(.*\S.*)$/
  ).test(url)
)

// Check if the given config has any errors
export let validConfig = (config: Config): boolean => {
  return (
    validPort(config.HttpPort) &&
    validPort(config.HttpsPort) &&
    validEndpoint(config.ConfigEndpoint, config) &&
    // Check that all endpoints are valid
    config.Endpoints
      .map(ep => validEndpoint(ep.Name, config) && validURL(ep.URL))
      .every(v => v == true)
  )
}