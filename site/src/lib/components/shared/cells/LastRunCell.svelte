<script lang="ts">
  import IconCircleCheck from '@tabler/icons-svelte/icons/circle-check';
  import IconCircleX from '@tabler/icons-svelte/icons/circle-x';
  import IconCircleMinus from '@tabler/icons-svelte/icons/circle-minus';
  import IconLoader2 from '@tabler/icons-svelte/icons/loader-2';
  import IconClock from '@tabler/icons-svelte/icons/clock';
  import IconHourglass from '@tabler/icons-svelte/icons/hourglass';
  import IconCircleDashed from '@tabler/icons-svelte/icons/circle-dashed';
  import { formatDateTime, getStartTime } from '$lib/utils';
  import type { ExecutionStatus, FlowLastRun } from '$lib/types';

  let {
    row,
    value,
    href
  }: {
    row: any;
    value: FlowLastRun | undefined;
    href: (row: any) => string;
  } = $props();

  const statusIcons: Record<ExecutionStatus, { icon: typeof IconClock; tone: string }> = {
    completed: { icon: IconCircleCheck, tone: 'success' },
    errored: { icon: IconCircleX, tone: 'danger' },
    cancelled: { icon: IconCircleMinus, tone: 'muted' },
    running: { icon: IconLoader2, tone: 'info' },
    pending: { icon: IconClock, tone: 'warning' },
    pending_approval: { icon: IconHourglass, tone: 'warning' }
  };

  const status = $derived(
    value ? (statusIcons[value.status] ?? { icon: IconCircleDashed, tone: 'muted' }) : null
  );
  const label = $derived(
    value
      ? value.status
          .split('_')
          .map((w) => w.charAt(0).toUpperCase() + w.slice(1))
          .join(' ')
      : ''
  );
</script>

{#if value && status}
  <a href={href(row)} class="last-run">
    <span class="cell-muted time">{formatDateTime(getStartTime(value), '-')}</span>
    <span
      class="status {status.tone}"
      class:spin={value.status === 'running'}
      role="img"
      aria-label={label}
      data-tooltip={label}
    >
      <status.icon size={16} />
    </span>
  </a>
{:else}
  <span class="cell-muted">-</span>
{/if}

<style>
  .last-run {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    text-decoration: none;
    white-space: nowrap;
  }

  .last-run:hover .time {
    text-decoration: underline;
  }

  .status {
    display: inline-flex;
    flex: 0 0 16px;
    width: 16px;
    height: 16px;
    justify-content: center;
  }

  .success { color: var(--success); }
  .danger { color: var(--danger); }
  .warning { color: var(--warning); }
  .info { color: var(--info); }
  .muted { color: var(--muted-foreground); }

  .spin :global(svg) {
    animation: spin 1s linear infinite;
  }

  @keyframes spin {
    to { transform: rotate(360deg); }
  }
</style>
