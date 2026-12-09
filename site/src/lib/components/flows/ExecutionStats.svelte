<script lang="ts">
  import { apiClient } from '$lib/apiClient';
  import { handleInlineError } from '$lib/utils/errorHandling';
  import type { ExecutionStatsResp } from '$lib/types';
  import IconCircleX from '@tabler/icons-svelte/icons/circle-x';
  import IconCircleCheck from '@tabler/icons-svelte/icons/circle-check';
  import IconPlayerPlay from '@tabler/icons-svelte/icons/player-play';
  import IconCalendar from '@tabler/icons-svelte/icons/calendar';
  import IconChevronDown from '@tabler/icons-svelte/icons/chevron-down';
  import IconCheck from '@tabler/icons-svelte/icons/check';

  let { namespace }: { namespace: string } = $props();

  type RangeKey = 'today' | 'yesterday' | '7d' | '30d';

  const DAY_MS = 24 * 60 * 60 * 1000;

  const startOfDay = (offsetDays = 0) => {
    const d = new Date();
    d.setHours(0, 0, 0, 0);
    d.setDate(d.getDate() + offsetDays);
    return d;
  };

  const ranges: { key: RangeKey; label: string; bounds: () => { from: Date; to: Date } }[] = [
    { key: 'today', label: 'Today', bounds: () => ({ from: startOfDay(), to: startOfDay(1) }) },
    { key: 'yesterday', label: 'Yesterday', bounds: () => ({ from: startOfDay(-1), to: startOfDay() }) },
    { key: '7d', label: 'Last 7 days', bounds: () => ({ from: new Date(Date.now() - 7 * DAY_MS), to: new Date() }) },
    { key: '30d', label: 'Last 30 days', bounds: () => ({ from: new Date(Date.now() - 30 * DAY_MS), to: new Date() }) },
  ];

  const popoverId = 'execution-stats-range-menu';

  let rangeKey = $state<RangeKey>('today');
  let stats = $state<ExecutionStatsResp | null>(null);
  let loading = $state(true);

  const selectedRange = $derived(ranges.find((r) => r.key === rangeKey) ?? ranges[0]);
  const inFlight = $derived(stats ? stats.running + stats.pending + stats.pending_approval : 0);

  $effect(() => {
    let cancelled = false;
    const { from, to } = selectedRange.bounds();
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

  const selectRange = (key: RangeKey) => {
    rangeKey = key;
    document.getElementById(popoverId)?.hidePopover();
  };

  const display = (value: number | undefined) => (stats && !loading ? String(value ?? 0) : '–');
</script>

<section class="mb-6" aria-label="Execution stats">
  <div class="hstack justify-between mb-4">
    <ot-dropdown>
      <button
        popovertarget={popoverId}
        data-variant="secondary"
        class="hstack gap-2 text-sm"
        aria-label="Time range: {selectedRange.label}"
      >
        <IconCalendar size={14} aria-hidden="true" />
        {selectedRange.label}
        <IconChevronDown size={14} aria-hidden="true" />
      </button>
      <div id={popoverId} popover="auto" role="menu">
        {#each ranges as range}
          <button
            role="menuitem"
            aria-current={rangeKey === range.key ? 'true' : undefined}
            onclick={() => selectRange(range.key)}
          >
            <span class="check" aria-hidden="true">
              {#if rangeKey === range.key}<IconCheck size={14} />{/if}
            </span>
            {range.label}
          </button>
        {/each}
      </div>
    </ot-dropdown>
  </div>

  <div class="stat-grid" aria-busy={loading}>
    <article class="card p-4">
      <div class="hstack justify-between">
        <div>
          <p class="text-sm text-light">Failed</p>
          <p class="stat-value">{display(stats?.errored)}</p>
        </div>
        <IconCircleX size={32} style="color: var(--danger)" aria-hidden="true" />
      </div>
    </article>
    <article class="card p-4">
      <div class="hstack justify-between">
        <div>
          <p class="text-sm text-light">Successful</p>
          <p class="stat-value">{display(stats?.completed)}</p>
        </div>
        <IconCircleCheck size={32} style="color: var(--success)" aria-hidden="true" />
      </div>
    </article>
    <article class="card p-4">
      <div class="hstack justify-between">
        <div>
          <p class="text-sm text-light">Running</p>
          <p class="stat-value">{display(inFlight)}</p>
          {#if stats && !loading && stats.pending_approval > 0}
            <p class="text-sm text-light">{stats.pending_approval} awaiting approval</p>
          {/if}
        </div>
        <IconPlayerPlay size={32} style="color: var(--info)" aria-hidden="true" />
      </div>
    </article>
  </div>
</section>

<style>
  .check {
    display: inline-flex;
    width: 14px;
  }

  .stat-value {
    font-size: var(--text-3);
    font-weight: 700;
  }
</style>
