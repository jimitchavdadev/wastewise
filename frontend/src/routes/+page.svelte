<script lang="ts">
  import { onMount } from 'svelte';
  import { binStatusLabel } from '$lib/waste';

  const API = import.meta.env.VITE_API_URL || 'http://127.0.0.1:14106/api/v1';

  interface Bin {
    bin_id: string;
    zone: string;
    stream: string;
    fill_pct: number;
    latitude: number;
    longitude: number;
    needs_pickup: boolean;
  }

  let bins = $state<Bin[]>([]);
  let routeStops = $state<Bin[]>([]);
  let totalKm = $state(0);
  let analytics = $state({ totalCollectedKg: 0, diversionRatePct: 0, openMissedPickups: 0 });
  let missed = $state<Array<{ id: number; bin_id: string; zone: string; notes: string; status: string }>>([]);
  let statusMsg = $state('');
  let errorMsg = $state('');
  let busy = $state(false);

  let reportBinId = $state('BIN-101');
  let reportFillPct = $state(85);
  let missedBinId = $state('BIN-101');
  let missedNotes = $state('');

  async function refresh() {
    try {
      const [bRes, aRes, mRes] = await Promise.all([
        fetch(`${API}/bins`),
        fetch(`${API}/analytics`),
        fetch(`${API}/missed-pickups`),
      ]);
      if (!bRes.ok || !aRes.ok || !mRes.ok) {
        throw new Error('Failed to load WasteWise data from backend');
      }
      const [b, a, m] = await Promise.all([bRes.json(), aRes.json(), mRes.json()]);
      bins = b;
      analytics = a;
      missed = m;
      if (b.length > 0 && !b.some((item: Bin) => item.bin_id === missedBinId)) {
        missedBinId = b[0].bin_id;
      }
      if (b.length > 0 && !b.some((item: Bin) => item.bin_id === reportBinId)) {
        reportBinId = b[0].bin_id;
      }
      errorMsg = '';
    } catch (err) {
      errorMsg = err instanceof Error ? err.message : 'Unable to reach WasteWise API';
    }
  }

  async function reportFill(e: Event) {
    e.preventDefault();
    errorMsg = '';
    busy = true;
    try {
      const res = await fetch(`${API}/bins/report`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ bin_id: reportBinId, fill_pct: Number(reportFillPct) }),
      });
      const out = await res.json();
      if (!res.ok) {
        errorMsg = out.error || 'Failed to update bin fill';
        return;
      }
      statusMsg = `Updated ${out.bin_id} to ${out.fill_pct}%`;
      await refresh();
    } catch {
      errorMsg = 'Network error updating bin fill';
    } finally {
      busy = false;
    }
  }

  async function planRoute(preserveStatus = false) {
    errorMsg = '';
    busy = true;
    try {
      const res = await fetch(`${API}/routes/plan`, { method: 'POST' });
      const out = await res.json();
      if (!res.ok) {
        errorMsg = out.error || 'Failed to optimize route';
        return;
      }
      routeStops = out.stops ?? [];
      totalKm = out.total_distance_km ?? 0;
      if (!preserveStatus) {
        statusMsg = `Planned ${routeStops.length} stops (${totalKm} km)`;
      }
    } catch {
      errorMsg = 'Network error optimizing route';
    } finally {
      busy = false;
    }
  }

  async function collectBin(binId: string) {
    errorMsg = '';
    busy = true;
    try {
      const res = await fetch(`${API}/bins/${binId}/collect`, { method: 'POST' });
      const out = await res.json();
      if (!res.ok) {
        errorMsg = out.error || 'Collection failed';
        return;
      }
      statusMsg = `Collected ${binId} (${out.weight_kg} kg)`;
      await refresh();
      await planRoute(true);
    } catch {
      errorMsg = 'Network error collecting bin';
    } finally {
      busy = false;
    }
  }

  async function reportMissed(e: Event) {
    e.preventDefault();
    if (!missedNotes.trim()) {
      errorMsg = 'Please enter a missed pickup reason';
      return;
    }
    errorMsg = '';
    busy = true;
    try {
      const selectedBin = bins.find((b) => b.bin_id === missedBinId);
      const res = await fetch(`${API}/missed-pickups`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          bin_id: missedBinId,
          zone: selectedBin?.zone ?? 'Downtown',
          notes: missedNotes.trim(),
        }),
      });
      const out = await res.json();
      if (!res.ok) {
        errorMsg = out.error || 'Failed to log missed pickup';
        return;
      }
      missedNotes = '';
      statusMsg = `Missed pickup #${out.id} logged`;
      await refresh();
    } catch {
      errorMsg = 'Network error logging missed pickup';
    } finally {
      busy = false;
    }
  }

  async function resolveMissed(id: number) {
    errorMsg = '';
    busy = true;
    try {
      const res = await fetch(`${API}/missed-pickups/${id}/resolve`, { method: 'PATCH' });
      const out = await res.json();
      if (!res.ok) {
        errorMsg = out.error || 'Failed to resolve missed pickup';
        return;
      }
      statusMsg = `Missed pickup #${id} resolved`;
      await refresh();
    } catch {
      errorMsg = 'Network error resolving missed pickup';
    } finally {
      busy = false;
    }
  }

  onMount(() => {
    void refresh();
  });
</script>

<style>
  .ww-shell { max-width: 1160px; margin: 0 auto; padding: 20px 16px; font-family: system-ui, sans-serif; color: #0f172a; }
  .ww-header { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 12px; margin-bottom: 20px; }
  .ww-kpis { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px; margin-bottom: 20px; }
  .ww-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px; }
  .ww-card { background: #fff; border: 1px solid #e2e8f0; border-radius: 10px; padding: 16px; }
  @media (max-width: 768px) {
    .ww-kpis, .ww-grid { grid-template-columns: 1fr; }
  }
</style>

<main class="ww-shell">
  <header class="ww-header">
    <div>
      <h1 style="margin:0;font-size:24px;">WasteWise Smart Waste Management</h1>
      <p style="margin:4px 0 0;color:#475569;font-size:13px;">Bin Fill Telemetry · Route Optimization · Collection Verification · Recycling Analytics</p>
    </div>
    {#if statusMsg}
      <span role="status" style="background:#ccfbf1;color:#115e59;padding:6px 12px;border-radius:999px;font-size:12px;font-weight:700;">{statusMsg}</span>
    {/if}
  </header>

  {#if errorMsg}
    <div role="alert" style="background:#fef2f2;border:1px solid #fecaca;color:#991b1b;padding:10px 14px;border-radius:8px;margin-bottom:16px;font-size:13px;">
      {errorMsg}
    </div>
  {/if}

  <section class="ww-kpis">
    <div class="ww-card"><div style="font-size:11px;color:#64748b;">RECYCLING DIVERSION</div><div style="font-size:22px;font-weight:700;color:#0f766e;">{analytics.diversionRatePct}%</div></div>
    <div class="ww-card"><div style="font-size:11px;color:#64748b;">TOTAL COLLECTED</div><div style="font-size:22px;font-weight:700;">{analytics.totalCollectedKg} kg</div></div>
    <div class="ww-card"><div style="font-size:11px;color:#64748b;">OPEN MISSED PICKUPS</div><div style="font-size:22px;font-weight:700;color:#be123c;">{analytics.openMissedPickups}</div></div>
  </section>

  <div class="ww-grid">
    <section class="ww-card">
      <h2 style="margin-top:0;font-size:16px;">Smart Bins ({bins.length})</h2>
      {#each bins as b}
        <div style="display:flex;justify-content:space-between;align-items:center;padding:8px 0;border-bottom:1px solid #f1f5f9;font-size:13px;gap:8px;">
          <div>
            <strong>{b.bin_id}</strong> ({b.zone} · {b.stream})
            <div style="font-size:11px;color:#64748b;">Fill: {b.fill_pct}% · {binStatusLabel(b.fill_pct)}</div>
          </div>
          <button type="button" aria-label={`Collect ${b.bin_id}`} disabled={busy || b.fill_pct === 0} onclick={() => collectBin(b.bin_id)} style="padding:5px 10px;border:1px solid #0f766e;color:#0f766e;background:#fff;border-radius:6px;cursor:pointer;">
            {b.fill_pct === 0 ? 'Empty' : 'Collect'}
          </button>
        </div>
      {/each}

      <form onsubmit={reportFill} style="margin-top:14px;padding-top:12px;border-top:1px solid #e2e8f0;display:flex;flex-wrap:wrap;gap:8px;align-items:end;">
        <div style="flex:1;min-width:120px;">
          <label for="report-bin" style="display:block;font-size:11px;color:#475569;margin-bottom:4px;">Bin Telemetry</label>
          <select id="report-bin" bind:value={reportBinId} style="width:100%;padding:6px;border:1px solid #cbd5e1;border-radius:6px;">
            {#each bins as b}<option value={b.bin_id}>{b.bin_id} ({b.zone})</option>{/each}
          </select>
        </div>
        <div style="width:90px;">
          <label for="report-fill" style="display:block;font-size:11px;color:#475569;margin-bottom:4px;">Fill %</label>
          <input id="report-fill" type="number" min="0" max="100" bind:value={reportFillPct} style="width:100%;padding:6px;border:1px solid #cbd5e1;border-radius:6px;" />
        </div>
        <button type="submit" disabled={busy} style="padding:7px 12px;background:#0f766e;color:#fff;border:none;border-radius:6px;cursor:pointer;">Update Fill</button>
      </form>
    </section>

    <section class="ww-card">
      <div style="display:flex;justify-content:space-between;align-items:center;gap:8px;">
        <h2 style="margin:0;font-size:16px;">Route Planner ({totalKm} km)</h2>
        <button type="button" disabled={busy} onclick={() => planRoute()} style="background:#0f766e;color:#fff;border:none;border-radius:8px;padding:7px 12px;cursor:pointer;">Optimize Route</button>
      </div>
      {#if routeStops.length === 0}
        <p style="font-size:12px;color:#64748b;">Click "Optimize Route" to sequence bins with fill &ge; 75%.</p>
      {:else}
        {#each routeStops as s, idx}
          <div style="padding:6px 0;border-bottom:1px solid #f1f5f9;font-size:13px;">#{idx + 1} <strong>{s.bin_id}</strong> — {s.zone} ({s.fill_pct}%)</div>
        {/each}
      {/if}

      <div style="margin-top:14px;padding-top:12px;border-top:1px solid #e2e8f0;">
        <h3 style="margin:0 0 8px;font-size:14px;">Missed Pickup Workflow ({missed.length})</h3>
        <form onsubmit={reportMissed} style="display:flex;flex-wrap:wrap;gap:8px;margin-bottom:10px;">
          <select aria-label="Missed pickup bin" bind:value={missedBinId} style="padding:6px;border:1px solid #cbd5e1;border-radius:6px;">
            {#each bins as b}<option value={b.bin_id}>{b.bin_id} ({b.zone})</option>{/each}
          </select>
          <input aria-label="Missed pickup reason" bind:value={missedNotes} placeholder="Missed pickup reason" style="flex:1;min-width:140px;padding:6px;border:1px solid #cbd5e1;border-radius:6px;" />
          <button type="submit" disabled={busy} style="padding:6px 10px;background:#be123c;color:#fff;border:none;border-radius:6px;cursor:pointer;">Report</button>
        </form>
        {#each missed as m}
          <div style="display:flex;justify-content:space-between;align-items:center;padding:6px 0;border-bottom:1px solid #f1f5f9;font-size:12px;gap:8px;">
            <div><strong>{m.bin_id}</strong> ({m.zone}) — {m.notes} <span style="color:#64748b;">[{m.status}]</span></div>
            {#if m.status === 'OPEN'}
              <button type="button" aria-label={`Resolve missed pickup ${m.id}`} disabled={busy} onclick={() => resolveMissed(m.id)} style="padding:4px 8px;background:#334155;color:#fff;border:none;border-radius:6px;cursor:pointer;font-size:11px;">Resolve</button>
            {/if}
          </div>
        {/each}
      </div>
    </section>
  </div>
</main>
