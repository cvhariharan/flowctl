<script lang="ts">
  import { untrack } from 'svelte';
  import { MAX_CUSTOM_RANGE_DAYS, addDays, toDateInput } from '$lib/utils/dateRange';

  let {
    initialFrom,
    initialTo,
    onApply,
    onClose
  }: {
    initialFrom: string;
    initialTo: string;
    onApply: (from: string, to: string) => void;
    onClose: () => void;
  } = $props();

  let dialogEl: HTMLDialogElement;
  let toInput: HTMLInputElement;
  let from = $state(untrack(() => initialFrom));
  let to = $state(untrack(() => initialTo));

  const today = toDateInput(new Date());
  const span = MAX_CUSTOM_RANGE_DAYS - 1;
  const clamp = (value: string, min: string, max: string) => (value < min ? min : value > max ? max : value);
  const earliest = (a: string, b: string) => (a < b ? a : b);

  const handleFromChange = () => {
    toInput.setCustomValidity('');
    if (from && to) to = clamp(to, from, earliest(addDays(from, span), today));
  };

  const handleToChange = () => {
    toInput.setCustomValidity('');
    if (from && to) from = clamp(from, addDays(to, -span), to);
  };

  $effect(() => {
    dialogEl?.showModal();
  });

  const handleSubmit = (event: SubmitEvent) => {
    event.preventDefault();
    if (to < from || to > addDays(from, span)) {
      toInput.setCustomValidity(`Pick an end date within ${MAX_CUSTOM_RANGE_DAYS} days of the start date.`);
      toInput.reportValidity();
      return;
    }
    onApply(from, to);
    dialogEl.close();
  };
</script>

<dialog bind:this={dialogEl} onclose={onClose} aria-labelledby="custom-range-title">
  <form onsubmit={handleSubmit}>
    <header>
      <h3 id="custom-range-title">Custom range</h3>
      <p class="text-light">
        Pick a range of up to {MAX_CUSTOM_RANGE_DAYS} days. Changing one date moves the other if needed.
      </p>
    </header>

    <section class="hstack gap-4">
      <div data-field style="flex: 1">
        <label for="custom-range-from">From</label>
        <input id="custom-range-from" type="date" bind:value={from} max={today} onchange={handleFromChange} required />
      </div>
      <div data-field style="flex: 1">
        <label for="custom-range-to">To</label>
        <input
          id="custom-range-to"
          type="date"
          bind:this={toInput}
          bind:value={to}
          max={today}
          onchange={handleToChange}
          required
        />
      </div>
    </section>

    <footer>
      <button type="button" data-variant="secondary" onclick={() => dialogEl.close()}>Cancel</button>
      <button type="submit">Apply</button>
    </footer>
  </form>
</dialog>
