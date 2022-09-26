<script lang="ts">
  import { config } from "./lib/config";
  import Endpoints from "./lib/Endpoints.svelte";
  import GeneralSettings from "./lib/GeneralSettings.svelte";
</script>

<header>
  <h1>Uncomplicated Reverse Proxy</h1>
</header>

<main>
  <div id="actions">
    <button on:click={() => config.getConfig()}>Refresh</button>
    <button on:click={() => config.setConfig()}>Apply Changes</button>
  </div>

  {#if $config != null}
    <GeneralSettings />
    <Endpoints />
  {/if}
</main>

<style>
  header {
    background-color: var(--fg-hl);
    border-radius: 10px;
  }

  h1 {
    margin: 0px;
    padding: 0.25em 0.25em 0.5em 0.25em;
  }

  #actions {
    margin-bottom: 10px;
    display: flex;
    flex-direction: row;
    justify-content: space-between;
  }
  #actions > button {
    font-size: 1.1rem;
  }
</style>
