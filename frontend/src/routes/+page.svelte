<script lang="ts">
  import { onMount } from 'svelte';
  import { binStatusLabel } from '$lib/waste';

  const API = 'http://127.0.0.1:14106/api/v1';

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

  let missedBinId = $state('BIN-101');
  let missedNotes = $state('');

  async function refresh() {
    const [b, a, m] = await Promise.all([
      fetch(`${API}/bins`).then((r) => r.json()),
      fetch(`${API}/analytics`).then((r) => r.json()),
      fetch(`${API}/missed-pickups`).then((r) => r.json()),
    ]);
    bins = b;
    analytics = a;
    missed = m;
  }

  async function planRoute() {
    const res = await fetch(`${API}/routes/plan`, { method: 'POST' });
    const out = await res.json();
    routeStops = out.stops;
    totalKm = out.total_distance_km;
    statusMsg = `Planned ${routeStops.length} stops (${totalKm} km)`;
  }

  async function collectBin(binId: string) {
    await fetch(`${API}/bins/${binId}/collect`, { method: 'POST' });
    statusMsg = `Collected ${binId}`;
    await refresh();
    await planRoute();
  }

  async function reportMissed() {
    if (!missedNotes.trim()) return;
    await fetch(`${API}/missed-pickups`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ bin_id: missedBinId, zone: 'Downtown', notes: missedNotes }),
    });
    missedNotes = '';
    statusMsg = 'Missed pickup logged';
    await refresh();
  }

  onMount(() => {
    void refresh();
  });
</script>

<div style="max-width:1160px;margin:0 auto;padding:24px;font-family:system-ui,sans-serif;color:#0f172a;">
  <header style="display:flex;justify-content:space-between;align-items:center;margin-bottom:20px;">
    <div>
      <h1 style="margin:0;font-size:24px;">WasteWise Smart Waste Management</h1>
      <p style="margin:4px 0 0;color:#475569;font-size:13px;">Bin Fill Telemetry · Route Optimization · Collection Verification · Recycling Analytics</p>
    </div>
    {#if statusMsg}
      <span style="background:#ccfbf1;color:#115e59;padding:6px 12px;border-radius:999px;font-size:12px;font-weight:700;">{statusMsg}</span>
    {/if}
  </header>

  <section style="display:grid;grid-template-columns:repeat(3,1fr);gap:12px;margin-bottom:20px;">
    <div style="background:#fff;border:1px solid #e2e8f0;border-radius:10px;padding:12px;">
      <div style="font-size:11px;color:#64748b;">RECYCLING DIVERSION</div>
      <div style="font-size:22px;font-weight:700;color:#0f766e;">{analytics.diversionRatePct}%</div>
    </div>
    <div style="background:#fff;border:1px solid #e2e8f0;border-radius:10px;padding:12px;">
      <div style="font-size:11px;color:#64748b;">TOTAL COLLECTED</div>
      <div style="font-size:22px;font-weight:700;">{analytics.totalCollectedKg} kg</div>
    </div>
    <div style="background:#fff;border:1px solid #e2e8f0;border-radius:10px;padding:12px;">
      <div style="font-size:11px;color:#64748b;">OPEN MISSED PICKUPS</div>
      <div style="font-size:22px;font-weight:700;color:#be123c;">{analytics.openMissedPickups}</div>
    </div>
  </section>

  <div style="display:grid;grid-template-columns:1fr 1fr;gap:16px;">
    <section style="background:#fff;border:1px solid #e2e8f0;border-radius:10px;padding:16px;">
      <h2 style="margin-top:0;font-size:16px;">Smart Bins ({bins.length})</h2>
      {#each bins as b}
        <div style="display:flex;justify-content:space-between;align-items:center;padding:8px 0;border-bottom:1px solid #f1f5f9;font-size:13px;">
          <div>
            <strong>{b.bin_id}</strong> ({b.zone} · {b.stream})
            <div style="font-size:11px;color:#64748b;">Fill: {b.fill_pct}% · {binStatusLabel(b.fill_pct)}</div>
          </div>
          <button onclick={() => collectBin(b.bin_id)} style="padding:5px 10px;border:1px solid #0f766e;color:#0f766e;background:#fff;border-radius:6px;cursor:pointer;">Collect</button>
        </div>
      {/each}
    </section>

    <section style="background:#fff;border:1px solid #e2e8f0;border-radius:10px;padding:16px;">
      <div style="display:flex;justify-content:space-between;align-items:center;">
        <h2 style="margin:0;font-size:16px;">Route Planner ({totalKm} km)</h2>
        <button onclick={planRoute} style="background:#0f766e;color:#fff;border:none;border-radius:8px;padding:7px 12px;cursor:pointer;">Optimize Route</button>
      </div>
      {#each routeStops as s, idx}
        <div style="padding:6px 0;border-bottom:1px solid #f1f5f9;font-size:13px;">
          #{idx + 1} <strong>{s.bin_id}</strong> — {s.zone} ({s.fill_pct}%)
        </div>
      {/each}

      <div style="margin-top:14px;padding-top:12px;border-top:1px solid #e2e8f0;">
        <h3 style="margin:0 0 8px;font-size:14px;">Missed Pickup Workflow ({missed.length})</h3>
        <div style="display:flex;gap:8px;">
          <input bind:value={missedNotes} placeholder="Missed pickup reason" style="flex:1;padding:6px;" />
          <button onclick={reportMissed} style="padding:6px 10px;background:#be123c;color:#fff;border:none;border-radius:6px;cursor:pointer;">Report</button>
        </div>
      </div>
    </section>
  </div>
</div>
