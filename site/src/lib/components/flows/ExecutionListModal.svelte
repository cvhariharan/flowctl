<script lang="ts">
  import { apiClient } from '$lib/apiClient';
  import { handleInlineError } from '$lib/utils/errorHandling';
  import { formatDateTime, formatDuration, getStartTime } from '$lib/utils';
  import type { ExecutionStatus, ExecutionSummary } from '$lib/types';
  import Pagination from '$lib/components/shared/Pagination.svelte';
  import StatusBadge from '$lib/components/shared/StatusBadge.svelte';
  import UserAvatarCell from '$lib/components/shared/cells/UserAvatarCell.svelte';

  const PAGE_SIZE = 10;

  let {
    namespace,
    title,
    rangeLabel,
    statuses,
    from,
    to,
    onClose
  }: {
    namespace: string;
    title: string;
    rangeLabel: string;
    statuses: ExecutionStatus[];
    from: Date;
    to: Date;
    onClose: () => void;
  } = $props();

  let dialogEl: HTMLDialogElement;
  let executions = $state<ExecutionSummary[]>([]);
  let totalCount = $state(0);
  let pageCount = $state(0);
  let currentPage = $state(1);
  let loading = $state(true);

  const basePath = $derived(`/view/${encodeURIComponent(namespace)}`);

  $effect(() => {
    dialogEl?.showModal();
  });

  $effect(() => {
    let cancelled = false;
    const pageNumber = currentPage;
    loading = true;

    apiClient.executions
      .list(namespace, {
        status: statuses,
        from: from.toISOString(),
        to: to.toISOString(),
        page: pageNumber,
        count_per_page: PAGE_SIZE
      })
      .then((result) => {
        if (cancelled) return;
        executions = result.executions || [];
        totalCount = result.total_count || 0;
        pageCount = result.page_count || 0;
      })
      .catch((err) => {
        if (cancelled) return;
        executions = [];
        handleInlineError(err, 'Unable to Load Executions');
      })
      .finally(() => {
        if (!cancelled) loading = false;
      });

    return () => {
      cancelled = true;
    };
  });

  const handlePageChange = (event: CustomEvent<{ page: number }>) => {
    currentPage = event.detail.page;
  };
</script>

<dialog bind:this={dialogEl} onclose={onClose} aria-labelledby="execution-list-title">
  <form method="dialog">
    <header>
      <h3 id="execution-list-title">{title}</h3>
    </header>

    <section>
      {#if loading}
        <div class="hstack justify-center gap-2 p-4" role="status">
          <span aria-busy="true"></span>
          <span class="text-light">Loading executions...</span>
        </div>
      {:else if executions.length === 0}
        <p class="text-light align-center p-4">No executions in this range.</p>
      {:else}
        <div class="table">
          <table>
            <thead>
              <tr>
                <th scope="col">Flow</th>
                <th scope="col">Exec ID</th>
                <th scope="col">Status</th>
                <th scope="col">Started</th>
                <th scope="col">Duration</th>
                <th scope="col">Triggered by</th>
              </tr>
            </thead>
            <tbody>
              {#each executions as execution (execution.id)}
                <tr>
                  <td>
                    <a class="cell-link" href="{basePath}/flows/{encodeURIComponent(execution.flow_id)}">{execution.flow_name}</a>
                  </td>
                  <td>
                    <a class="cell-link-mono" href="{basePath}/results/{encodeURIComponent(execution.flow_id)}/{execution.id}">{execution.id.substring(0, 8)}</a>
                  </td>
                  <td><StatusBadge value={execution.status} /></td>
                  <td class="cell-muted">{formatDateTime(getStartTime(execution))}</td>
                  <td class="cell-muted">{formatDuration(getStartTime(execution), execution.completed_at)}</td>
                  <td><UserAvatarCell row={execution} value={execution.triggered_by} /></td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      {/if}
      <Pagination {currentPage} totalPages={pageCount} {loading} on:page-change={handlePageChange} />
    </section>

    <footer>
      <button type="submit" data-variant="secondary">Close</button>
    </footer>
  </form>
</dialog>

<style>
  dialog {
    width: min(100% - var(--space-8), 60rem);
  }
</style>
