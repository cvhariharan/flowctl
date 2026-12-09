<script lang="ts">
  import { apiClient } from '$lib/apiClient';
  import { handleInlineError } from '$lib/utils/errorHandling';
  import type { ExecutionStatsResp, ExecutionStatus } from '$lib/types';
  import ExecutionListModal from './ExecutionListModal.svelte';
  import CustomRangeDialog from './CustomRangeDialog.svelte';
  import { addDays, dateInputBounds, formatDateInputRange, toDateInput } from '$lib/utils/dateRange';
  import IconCircleX from '@tabler/icons-svelte/icons/circle-x';
  import IconCircleCheck from '@tabler/icons-svelte/icons/circle-check';
  import IconPlayerPlay from '@tabler/icons-svelte/icons/player-play';
  import IconCalendar from '@tabler/icons-svelte/icons/calendar';
  import IconChevronDown from '@tabler/icons-svelte/icons/chevron-down';
  import IconCheck from '@tabler/icons-svelte/icons/check';

  let { namespace }: { namespace: string } = $props();

  type PresetKey = '1h' | '12h' | '24h' | '7d';
  type CustomRange = { from: string; to: string };

  const HOUR_MS = 60 * 60 * 1000;

  const presets: { key: PresetKey; label: string; durationMs: number }[] = [
    { key: '1h', label: 'Last hour', durationMs: HOUR_MS },
    { key: '12h', label: 'Last 12 hours', durationMs: 12 * HOUR_MS },
    { key: '24h', label: 'Last 24 hours', durationMs: 24 * HOUR_MS },
    { key: '7d', label: 'Last 7 days', durationMs: 7 * 24 * HOUR_MS }
  ];

  type StatCard = {
    label: string;
    title: string;
    statuses: ExecutionStatus[];
    Icon: typeof IconCircleX;
    color: string;
    count: (s: ExecutionStatsResp) => number;
    note?: (s: ExecutionStatsResp) => string | null;
  };

  const cards: StatCard[] = [
    { label: 'Failed', title: 'Failed executions', statuses: ['errored'], Icon: IconCircleX, color: 'var(--danger)', count: (s) => s.errored },
    { label: 'Successful', title: 'Successful executions', statuses: ['completed'], Icon: IconCircleCheck, color: 'var(--success)', count: (s) => s.completed },
    {
      label: 'Running',
      title: 'Running executions',
      statuses: ['running', 'pending', 'pending_approval'],
      Icon: IconPlayerPlay,
      color: 'var(--info)',
      count: (s) => s.running + s.pending + s.pending_approval,
      note: (s) => (s.pending_approval > 0 ? `${s.pending_approval} awaiting approval` : null)
    }
  ];

  const popoverId = 'execution-stats-range-menu';

  let presetKey = $state<PresetKey | null>('24h');
  let customRange = $state<CustomRange | null>(null);
  let showCustomRange = $state(false);
  let stats = $state<ExecutionStatsResp | null>(null);
  let loading = $state(true);
  let bounds = $state({ from: new Date(), to: new Date() });
  let openCard = $state<StatCard | null>(null);

  const selectedPreset = $derived(presets.find((p) => p.key === presetKey));
  const rangeLabel = $derived(
    customRange ? formatDateInputRange(customRange.from, customRange.to) : (selectedPreset?.label ?? '')
  );

  const computeBounds = () => {
    if (customRange) return dateInputBounds(customRange.from, customRange.to);
    const to = new Date();
    return { from: new Date(to.getTime() - (selectedPreset?.durationMs ?? 0)), to };
  };

  $effect(() => {
    let cancelled = false;
    const { from, to } = computeBounds();
    bounds = { from, to };
    loading = true;

    apiClient.executions
      .stats(namespace, { from: from.toISOString(), to: to.toISOString() })
      .then((result) => {
        if (!cancelled) stats = result;
      })
      .catch((err) => {
        if (cancelled) return;
        stats = null;
        handleInlineError(err, 'Unable to Load Execution Stats');
      })
      .finally(() => {
        if (!cancelled) loading = false;
      });

    return () => {
      cancelled = true;
    };
  });

  const selectPreset = (key: PresetKey) => {
    presetKey = key;
    customRange = null;
    document.getElementById(popoverId)?.hidePopover();
  };

  const openCustomRange = () => {
    document.getElementById(popoverId)?.hidePopover();
    showCustomRange = true;
  };

  const applyCustomRange = (from: string, to: string) => {
    customRange = { from, to };
    presetKey = null;
  };

  const customInitial = $derived(
    customRange ?? { from: addDays(toDateInput(new Date()), -6), to: toDateInput(new Date()) }
  );

  const display = (card: StatCard) => (stats && !loading ? String(card.count(stats)) : '–');
</script>

<section class="mb-6" aria-label="Execution stats">
  <div class="hstack justify-between mb-4">
    <ot-dropdown>
      <button
        popovertarget={popoverId}
        data-variant="secondary"
        class="hstack gap-2 text-sm"
        aria-label="Time range: {rangeLabel}"
      >
        <IconCalendar size={14} aria-hidden="true" />
        {rangeLabel}
        <IconChevronDown size={14} aria-hidden="true" />
      </button>
      <div id={popoverId} popover="auto" role="menu">
        {#each presets as preset}
          <button
            role="menuitem"
            aria-current={presetKey === preset.key ? 'true' : undefined}
            onclick={() => selectPreset(preset.key)}
          >
            <span class="check" aria-hidden="true">
              {#if presetKey === preset.key}<IconCheck size={14} />{/if}
            </span>
            {preset.label}
          </button>
        {/each}
        <hr />
        <button
          role="menuitem"
          aria-current={customRange ? 'true' : undefined}
          aria-haspopup="dialog"
          onclick={openCustomRange}
        >
          <span class="check" aria-hidden="true">
            {#if customRange}<IconCheck size={14} />{/if}
          </span>
          Custom range…
        </button>
      </div>
    </ot-dropdown>
  </div>

  <div class="stat-grid">
    {#each cards as card (card.label)}
      <button
        type="button"
        class="stat-card outline p-4 align-left"
        aria-haspopup="dialog"
        onclick={() => (openCard = card)}
      >
        <div class="hstack justify-between w-100">
          <div>
            <p class="text-sm text-light">{card.label}</p>
            <p class="stat-value">{display(card)}</p>
            {#if stats && !loading && card.note?.(stats)}
              <p class="text-sm text-light">{card.note(stats)}</p>
            {/if}
          </div>
          <card.Icon size={32} style="color: {card.color}" aria-hidden="true" />
        </div>
      </button>
    {/each}
  </div>
</section>

{#if openCard}
  <ExecutionListModal
    {namespace}
    title={openCard.title}
    {rangeLabel}
    statuses={openCard.statuses}
    from={bounds.from}
    to={bounds.to}
    onClose={() => (openCard = null)}
  />
{/if}

{#if showCustomRange}
  <CustomRangeDialog
    initialFrom={customInitial.from}
    initialTo={customInitial.to}
    onApply={applyCustomRange}
    onClose={() => (showCustomRange = false)}
  />
{/if}

<style>
  .check {
    display: inline-flex;
    width: 14px;
  }

  [role='menu'] hr {
    margin: var(--space-1) 0;
  }

  .stat-card {
    background-color: var(--card);
    box-shadow: var(--shadow-small);
  }

  .stat-card:hover {
    background-color: var(--accent);
  }

  .stat-value {
    font-size: var(--text-3);
    font-weight: 700;
  }
</style>
