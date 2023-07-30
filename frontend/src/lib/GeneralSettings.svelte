<script lang="ts">
  import { config } from "./config";
  import { validPort, validEndpoint } from "./validation";
</script>

<div class="settingsArea">
  <h2>Proxy settings:</h2>

  <div class="generalSettings">
    <div class="row">
      <h3>Ports:</h3>
      <label for="port">
        HTTP:
        <input
          type="text"
          bind:value={$config.HttpPort}
          class:error={!validPort($config.HttpPort)}
        />
      </label>
      <label for="port">
        HTTPS:
        <input
          type="text"
          bind:value={$config.HttpsPort}
          class:error={!validPort($config.HttpsPort)}
        />
      </label>
    </div>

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
    flex-direction: column;
  }

  /* .row {
    display: flex;
    flex-direction: row;
    flex-wrap: wrap;
    justify-content: space-between;
  } */
</style>
