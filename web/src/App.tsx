import { useState, useCallback } from 'react';
import { useSimulation } from './hooks/useSimulation';
import { MapView } from './components/MapView';
import { InfoPanel } from './components/InfoPanel';
import { AgentPanel } from './components/AgentPanel';
import { AgentGrid } from './components/AgentGrid';

function App() {
  const { connected, airport, state, episodes, pause, setSpeed } = useSimulation();
  const [selectedAgentId, setSelectedAgentId] = useState<number | null>(null);
  const [isPaused, setIsPaused] = useState(false);
  const [speedValue, setSpeedValue] = useState(1);
  const [darkMode, setDarkMode] = useState(true);

  const handlePause = useCallback((paused: boolean) => {
    setIsPaused(paused);
    pause(paused);
  }, [pause]);

  const handleSpeedChange = useCallback((speed: number) => {
    setSpeedValue(speed);
    setSpeed(speed);
  }, [setSpeed]);

  const toggleDarkMode = useCallback(() => {
    setDarkMode((prev) => !prev);
  }, []);

  const selectedAgent = state?.agents.find((a) => a.id === selectedAgentId) ?? null;

  // Get last few episodes for header
  const recentEpisodes = episodes.slice(-5).reverse();

  return (
    <div className={`${darkMode ? '' : 'light'} h-screen flex flex-col bg-[var(--bg-primary)]`}>
      {/* Header */}
      <header className="h-12 px-4 flex items-center justify-between border-b border-[var(--bg-tertiary)] bg-[var(--bg-secondary)]">
        {/* Left: Logo + Status */}
        <div className="flex items-center gap-3">
          <span className="text-xl">🛫</span>
          <h1 className="font-bold text-sm">Airport Simulator</h1>
          <span className="text-xs px-1.5 py-0.5 rounded bg-[var(--accent-purple)]/20 text-[var(--accent-purple)]">
            RL
          </span>
          {state && (
            <span className="text-xs text-[var(--text-secondary)] hidden sm:inline">
              Ep {state.metrics.episode}/{state.metrics.totalEpisodes} • {state.metrics.phase}
            </span>
          )}
        </div>

        {/* Center: Recent Episodes */}
        <div className="hidden md:flex items-center gap-2">
          <span className="text-xs text-[var(--text-secondary)]">Recent:</span>
          {recentEpisodes.length > 0 ? (
            recentEpisodes.map((ep, i) => (
              <span
                key={i}
                className={`text-xs font-mono px-1.5 py-0.5 rounded ${
                  ep.return >= 0 ? 'bg-green-500/20 text-green-400' : 'bg-red-500/20 text-red-400'
                }`}
                title={`Episode ${ep.episode}: ${ep.return.toFixed(2)}`}
              >
                {ep.return >= 0 ? '+' : ''}{ep.return.toFixed(1)}
              </span>
            ))
          ) : (
            <span className="text-xs text-[var(--text-secondary)]">-</span>
          )}
        </div>

        {/* Right: Controls */}
        <div className="flex items-center gap-2">
          {/* Pause/Resume */}
          <button
            onClick={() => handlePause(!isPaused)}
            className={`px-2 py-1 rounded text-xs font-medium transition-colors ${
              isPaused 
                ? 'bg-green-600 hover:bg-green-700 text-white' 
                : 'bg-yellow-600 hover:bg-yellow-700 text-white'
            }`}
          >
            {isPaused ? '▶' : '⏸'}
          </button>
          
          {/* Speed */}
          <div className="flex items-center gap-1">
            <span className="text-xs text-[var(--text-secondary)] w-8">{speedValue >= 10 ? speedValue.toFixed(0) : speedValue.toFixed(1)}x</span>
            <input
              type="range"
              min="0.1"
              max="20"
              step="0.1"
              value={speedValue}
              onChange={(e) => handleSpeedChange(parseFloat(e.target.value))}
              className="w-20"
            />
          </div>

          {/* Dark mode */}
          <button
            onClick={toggleDarkMode}
            className="p-1 rounded hover:bg-[var(--bg-tertiary)] transition-colors"
            title={darkMode ? 'Light mode' : 'Dark mode'}
          >
            {darkMode ? '☀️' : '🌙'}
          </button>
        </div>
      </header>

      {/* Main content - split vertically 50/50 */}
      <div className="flex-1 flex flex-col overflow-hidden min-h-0">
        {/* Top section: 3 columns (50% height) */}
        <div className="h-1/2 flex overflow-hidden min-h-0">
          {/* Left: General Info */}
          <aside className="w-56 p-3 border-r border-[var(--bg-tertiary)] bg-[var(--bg-secondary)] overflow-hidden">
            <InfoPanel state={state} connected={connected} />
          </aside>

          {/* Center: Agents List */}
          <main className="flex-1 p-3 overflow-hidden flex flex-col min-w-0">
            <div className="flex items-center justify-between mb-2">
              <h3 className="text-xs font-semibold text-[var(--text-secondary)] uppercase">
                Agents ({state?.agentCounts.total ?? 0})
              </h3>
              <div className="flex gap-2 text-xs">
                <span className="flex items-center gap-1">
                  <span className="w-1.5 h-1.5 rounded-full bg-blue-500"></span>
                  {state?.agentCounts.active ?? 0}
                </span>
                <span className="flex items-center gap-1">
                  <span className="w-1.5 h-1.5 rounded-full bg-green-500"></span>
                  {state?.agentCounts.boarded ?? 0}
                </span>
                <span className="flex items-center gap-1">
                  <span className="w-1.5 h-1.5 rounded-full bg-red-500"></span>
                  {state?.agentCounts.missed ?? 0}
                </span>
              </div>
            </div>
            <div className="flex-1 overflow-y-auto bg-[var(--bg-tertiary)]/30 rounded p-2">
              <AgentGrid
                agents={state?.agents ?? []}
                selectedAgentId={selectedAgentId}
                onSelectAgent={setSelectedAgentId}
              />
            </div>
          </main>

          {/* Right: Agent Details */}
          <aside className="w-72 p-3 border-l border-[var(--bg-tertiary)] bg-[var(--bg-secondary)] overflow-hidden">
            <AgentPanel
              agent={selectedAgent}
              nodes={airport?.nodes ?? []}
              nowSec={state?.nowSec ?? 0}
            />
          </aside>
        </div>

        {/* Bottom section: Map (50% height) */}
        <div className="h-1/2 min-h-0 border-t border-[var(--bg-tertiary)] bg-[var(--bg-secondary)] p-3 overflow-hidden">
          <div className="w-full h-full bg-[var(--bg-primary)] rounded overflow-hidden">
            <MapView
              airport={airport}
              agents={state?.agents ?? []}
              selectedAgentId={selectedAgentId}
              onSelectAgent={setSelectedAgentId}
            />
          </div>
        </div>
      </div>
    </div>
  );
}

export default App;
