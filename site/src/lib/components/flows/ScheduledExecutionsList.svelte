<script lang="ts">
  import type { UpcomingRun } from '$lib/types';
  import Pagination from '$lib/components/shared/Pagination.svelte';

  let {
    runs = [],
    totalCount = 0,
    namespace,
    flowId,
    title = 'Upcoming Scheduled Runs',
    currentPage = 1,
    totalPages = 1,
    loading = false,
    onPageChange
  }: {
    runs: UpcomingRun[];
    totalCount?: number;
    namespace: string;
    flowId: string;
    title?: string;
    currentPage?: number;
    totalPages?: number;
    loading?: boolean;
    onPageChange?: (page: number) => void;
  } = $props();

  let paginated = $derived(totalPages > 1);
</script>

{#if runs.length > 0}
  <article class="card">
    <header>
      <h3>{title}</h3>
      {#if !paginated}
        <p class="text-lighter text-xs">{totalCount} {totalCount === 1 ? 'run' : 'runs'} scheduled</p>
      {/if}
    </header>
    <div class="table">
      <table>
        <thead>
          <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Scheduled Time</th>
            <th>Exec ID</th>
          </tr>
        </thead>
        <tbody>
          {#each runs as run}
            <tr>
              <td class="name-col">
                <span class="schedule-name" title={run.name || undefined}>{run.name || '-'}</span>
              </td>
              <td>
                {#if run.type === 'cron'}
                  <code>{run.cron}</code>
                {:else}
                  Scheduled
                {/if}
              </td>
              <td>
                {new Date(run.scheduled_at).toLocaleString()}
              </td>
              <td>
                {#if run.exec_id}
                  <a href="/view/{encodeURIComponent(namespace)}/results/{flowId}/{run.exec_id}" style="font-family: var(--font-mono); font-size: var(--text-7)">
                    {run.exec_id.substring(0, 8)}
                  </a>
                {:else}
                  <span class="text-lighter">-</span>
                {/if}
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
    {#if paginated}
      <footer class="hstack justify-end">
        <Pagination
          {currentPage}
          {totalPages}
          {loading}
          on:page-change={(e) => onPageChange?.(e.detail.page)}
        />
      </footer>
    {/if}
  </article>
{/if}

<style>
  .name-col {
    max-width: 14rem;
  }
  .schedule-name {
    display: block;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
</style>
