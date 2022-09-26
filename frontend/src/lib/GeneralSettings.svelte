<script lang="ts">
  import { config } from "./config";
  import { validPort, validEndpoint } from "./validation";
</script>

<div class="settingsArea">
  <h2>Proxy settings:</h2>

  <div class="generalSettings">
    <label for="port">
      Port:
      <input
        type="text"
        bind:value={$config.Port}
        class:error={!validPort($config.Port)}
      />
    </label>

    <label for="config_location">
      Config endpoint:
      <input
        type="text"
        bind:value={$config.ConfigEndpoint}
        class:error={!validEndpoint($config.ConfigEndpoint, $config)}
      />
    </label>
  </div>
</div>

<style>
  .generalSettings {
    display: flex;
    flex-direction: row;
    flex-wrap: wrap;
    justify-content: space-evenly;
  }
</style>
