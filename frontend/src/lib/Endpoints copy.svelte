<script lang="ts">
  import { config } from "./config";
  import { validEndpoint, validURL } from "./validation";
</script>

<div class="settingsArea">
  <h2>Endpoints:</h2>

  {#each $config.Endpoints as endpoint}
    <div class="endpoint">
      <input
        type="text"
        placeholder="Name"
        bind:value={endpoint.Name}
        class:error={!validEndpoint(endpoint.Name, $config)}
      />
      <span>&rightarrow;</span>
      <input
        type="text"
        placeholder="URL"
        bind:value={endpoint.URL}
        class:error={!validURL(endpoint.URL)}
      />
      <button on:click={() => config.removeEndpoint(endpoint)}
        >&ensp;X&ensp;</button
      >
    </div>
  {/each}

  <button id="addEndpoint" on:click={() => config.addEndpoint()}>Add</button>
</div>

<style>
  .endpoint,
  button {
    margin: 5px 2px;
  }

  .endpoint {
    display: flex;
    flex-direction: row;
  }
  .endpoint > * {
    margin: 0 2px;
  }
  .endpoint input {
    flex-grow: 1;
    padding: 2px 5px;
    text-align: center;
  }

  #addEndpoint {
    width: 85%;
    margin: 0 auto;
    display: block;
  }
</style>
