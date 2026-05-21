package reports

const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <title>Latency Chart</title>
  <script src="https://cdn.jsdelivr.net/npm/chart.js@4"></script>
  <style>
    body { font-family: sans-serif; max-width: 960px; margin: 40px auto; padding: 0 20px; }
    canvas { margin-top: 24px; }
  </style>
</head>
<body>
  <h2>Latency Over Time</h2>
  <canvas id="chart"></canvas>
  <script>
    const labels = %s;
    const avgMs  = %s;
    const p95Ms  = %s;
    new Chart(document.getElementById('chart'), {
      type: 'line',
      data: {
        labels: labels,
        datasets: [
          { label: 'Avg latency (ms)', data: avgMs,  borderColor: '#3b82f6', tension: 0.2, pointRadius: 0 },
          { label: 'p95 latency (ms)', data: p95Ms,  borderColor: '#ef4444', tension: 0.2, pointRadius: 0 }
        ]
      },
      options: {
        responsive: true,
        plugins: { legend: { position: 'top' } },
        scales: {
          x: { title: { display: true, text: 'Second' } },
          y: { title: { display: true, text: 'Latency (ms)' }, beginAtZero: true }
        }
      }
    });
  </script>
</body>
</html>`
