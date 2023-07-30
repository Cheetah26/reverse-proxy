import { writable } from "svelte/store";
import { validConfig } from "./validation";

// Structs matching the proxy server's config
export interface Config {
  HttpPort: number;
  HttpsPort: number;
  ConfigEndpoint: string;
  Endpoints: Array<Endpoint>;
  ErrorMessage: string;
}
export interface Endpoint {
  Name: string;
  URL: string;
  Enabled: boolean;
  // Protocols: string[];
}

// Const used for created new endpoints
export const EmptyEndpoint: Endpoint = {
  Name: "",
  URL: "",
  Enabled: true,
  // Protocols: ["http"]
}

// Custom Svelte store
export let config = (() => {
  let { subscribe, set, update } = writable<Config>();

  let config;
  subscribe((c) => config = c);
  getConfig();

  // Retrieve the configuration from the proxy server
  function getConfig() {
    set(null)
    fetch("/config", {
      headers: new Headers({
        'Access-Control-Allow-Origin': 'Accept'
      }),
    }).then((response) => {
      if (response.status != 200) {
        alert(`Get Config: Server Response ${response.status} \nError: '${response.body}'`);
        return;
      }

      response.json().then((newConfig) => {
        set(newConfig);
      })
    })
  }

  // Send local changes to the server
  function setConfig() {
    if (!validConfig(config)) {
      alert("Please fix any errors in the configuration before submitting")
      return
    }

    fetch("/config", {
      method: "PUT",
      headers: {
        "Content-Type": "application/json"
      },
      redirect: "manual",
      body: JSON.stringify(config),
    }).then((response) => {
      if (response.status != 200) {
        alert(`Set Config: Server Response ${response.status} \nError: '${response.body}'`);
        return;
      }
      alert("Config applied sucessfully, reloading")
      response.text().then((location) => window.location.href = location)
    }).catch((error) => console.log(error))
  }

  // Add an endpoint to the local list of endpoints
  // If no values are specified, adds an endpoint with blank fields
  function addEndpoint(endpoint: Endpoint = structuredClone(EmptyEndpoint)) {
    update((config) => {
      config.Endpoints.push(endpoint);
      return config;
    })
  }

  // Remove a specific endpoint from the local list of endpoints
  function removeEndpoint(endpoint: Endpoint) {
    update((config) => {
      let index = config.Endpoints.indexOf(endpoint);
      if (index != -1) {
        config.Endpoints.splice(index, 1);
      }
      return config;
    })
  }

  return {
    subscribe,
    set,
    update,
    getConfig,
    setConfig,
    addEndpoint,
    removeEndpoint,
  }
})();