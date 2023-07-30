<script lang="ts">
  import { element, onMount } from "svelte/internal";
  import { config, type Endpoint } from "./config";
  import { validEndpoint, validURL } from "./validation";
  import ProtocolSelector from "./ProtocolSelector.svelte";

  function reorder(endpoint, dir) {
    let idx = $config.Endpoints.indexOf(endpoint);

    if (dir == "up" && idx > 0) {
      $config.Endpoints[idx] = $config.Endpoints[idx - 1]; // Copy next element into current element's slot
      $config.Endpoints[idx - 1] = endpoint; // Move endpoint up one on the list
    }

    if (dir == "down" && idx < $config.Endpoints.length - 1) {
      $config.Endpoints[idx] = $config.Endpoints[idx + 1];
      $config.Endpoints[idx + 1] = endpoint;
    }
  }
</script>

<div class="settingsArea">
  <h2>Endpoints:</h2>

  <table>
    <thead>
      <tr>
        <th>Move</th>
        <th>Enabled</th>
        <th>Name</th>
        <th />
        <th>URL</th>
        <!-- <th>Protocols</th> -->
      </tr>
    </thead>
    <tbody>
      {#each $config.Endpoints as endpoint}
        <tr>
          <td>
            <button on:click={() => reorder(endpoint, "up")}>▲</button>
            <button on:click={() => reorder(endpoint, "down")}>▼</button>
          </td>
          <td>
            <input type="checkbox" bind:checked={endpoint.Enabled} />
          </td>
          <td>
            <input
              type="text"
              placeholder="Name"
              bind:value={endpoint.Name}
              class:error={!validEndpoint(endpoint.Name, $config)}
            />
          </td>
          <td><span>&rightarrow;</span></td>
          <td>
            <input
              type="text"
              placeholder="URL"
              bind:value={endpoint.URL}
              class:error={!validURL(endpoint.URL)}
            />
          </td>
          <!-- <td>
            <ProtocolSelector bind:enabled={endpoint.Protocols} />
          </td> -->
          <td>
            <button on:click={() => config.removeEndpoint(endpoint)}
              >&ensp;X&ensp;</button
            >
          </td>
        </tr>
      {/each}
    </tbody>
  </table>
  <button id="addEndpoint" on:click={() => config.addEndpoint()}>Add</button>
</div>

<style>
  table {
    width: 100%;
    border-collapse: collapse;
  }

  th {
    border-bottom: 2px solid grey;
  }

  th,
  td {
    padding: 2px 5px;
    text-align: center;
  }

  td input[type="text"] {
    width: 100%;
  }

  #addEndpoint {
    width: 85%;
    margin: 0 auto;
    display: block;
  }
</style>
