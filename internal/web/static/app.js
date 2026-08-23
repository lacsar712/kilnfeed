// kilnfeed dashboard placeholder — production UI polls kiln API.
document.addEventListener('DOMContentLoaded', () => {
  const defaults = {
    kilnState: 'ready',
    feedState: 'running',
    rpm: '1.30',
    fedKg: '100.0',
    meanTph: '8.50',
    peakTph: '8.50',
    samples: '5',
    trimEvents: '1',
  };
  document.getElementById('kiln-state').textContent = defaults.kilnState;
  document.getElementById('feed-state').textContent = defaults.feedState;
  document.getElementById('rpm').textContent = defaults.rpm;
  document.getElementById('fed-kg').textContent = defaults.fedKg;
  document.getElementById('mean-tph').textContent = defaults.meanTph;
  document.getElementById('peak-tph').textContent = defaults.peakTph;
  document.getElementById('samples').textContent = defaults.samples;
  document.getElementById('trim-events').textContent = defaults.trimEvents;
});
