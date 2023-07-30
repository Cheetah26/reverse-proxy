<script lang="ts">
  import { onMount } from "svelte";

  const PROTOCOLS = ["http", "https"];

  let selected = {};
  onMount(() => {
    console.log(enabled);
    PROTOCOLS.forEach((proto) => {
      selected[proto] = enabled.includes(proto);
    });
    console.log(selected);
  });

  function update(proto) {
    // Add protocol if it is selected and not already on the list
    if (selected[proto] && !enabled.includes(proto)) {
      enabled.push(proto);
      return;
    }

    // Find the index for splicing and double check that it is
    // actually in the list at the same time
    let idx = enabled.indexOf(proto);
    if (idx != -1) {
      enabled.splice(idx, 1);
    }
  }

  export let enabled: string[];
</script>

{#each PROTOCOLS as proto}
  <label for={proto}>
    {proto}:
    <input
      type="checkbox"
      bind:checked={selected[proto]}
      on:change={() => update(proto)}
    />
  </label>
{/each}

<style>
  input {
    margin: 0 -3px;
  }
  label {
    margin: 0 3px;
  }
</style>
