import { useState, useCallback, useMemo } from 'react';
import { useSimulation } from './hooks/useSimulation';
import { MapView } from './components/MapView';
import { InfoPanel } from './components/InfoPanel';
import { AgentPanel } from './components/AgentPanel';
import { AgentGrid } from './components/AgentGrid';
import { HistoryPanel } from './components/HistoryPanel';
import { EpisodeModal } from './components/EpisodeModal';
import type { EpisodeMessage } from './types';

function App() {
  const { connected, airport, state, episodes, settings, debugLogs, pause, setSpeed } = useSimulation();
  const [selectedAgentId, setSelectedAgentId] = useState<number | null>(null);
  const [isPaused, setIsPaused] = useState(false);
  const [speedValue, setSpeedValue] = useState(20);
  const [darkMode, setDarkMode] = useState(true);
  const [showHistoryPanel, setShowHistoryPanel] = useState(false);
  const [selectedEpisode, setSelectedEpisode] = useState<EpisodeMessage | null>(null);
  const [hoveredTimelineNode, setHoveredTimelineNode] = useState<number | null>(null);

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

  // All agents for the list (including missed ones, shown with ❌)
  const allAgents = state?.agents ?? [];
  
  // Only show active agents on map (not missed, not boarded, must have arrived)
  const mapAgents = useMemo(
    () => allAgents.filter((a) => a.arrived && !a.boarded && !a.missed),
    [allAgents]
  );

  const selectedAgent = allAgents.find((a) => a.id === selectedAgentId) ?? null;

  // Get last few episodes for header
  const recentEpisodes = episodes.slice(-5).reverse();

  return (
    <div className={`${darkMode ? '' : 'light'} h-screen flex flex-col bg-[var(--bg-primary)]`}>
      {/* Header */}
      <header className="h-12 px-4 flex items-center justify-between border-b border-[var(--bg-tertiary)] bg-[var(--bg-secondary)] shrink-0">
        {/* Left: Logo + Status */}
        <div className="flex items-center gap-3">
          <span className="text-xl">🛫</span>
          <h1 className="font-bold text-sm">Airport Simulator</h1>
          <div
            className={`w-2.5 h-2.5 rounded-full ${connected ? 'bg-green-500' : 'bg-red-500'}`}
            title={connected ? 'Connected' : 'Disconnected'}
          />
          {state && (
            <span className="text-xs text-[var(--text-secondary)] hidden sm:inline">
              Ep {state.metrics.episode}/{state.metrics.totalEpisodes} • {state.metrics.phase}
            </span>
          )}
        </div>

        {/* Center: History */}
        <div className="hidden md:flex items-center gap-2 relative">
          <span className="text-xs text-[var(--text-secondary)]">History:</span>
          {recentEpisodes.length > 0 ? (
            recentEpisodes.map((ep, index) => (
              <button
                key={`${ep.episode}-${ep.isEval ? 'eval' : 'train'}-${index}`}
                onClick={() => setSelectedEpisode(ep)}
                className={`text-xs font-mono px-1.5 py-0.5 rounded cursor-pointer hover:opacity-80 transition-opacity ${
                  ep.isEval
                    ? 'bg-purple-500/20 text-purple-400 ring-1 ring-purple-500/30'
                    : ep.return >= 0
                      ? 'bg-green-500/20 text-green-400'
                      : 'bg-red-500/20 text-red-400'
                }`}
                title={`${ep.isEval ? '[EVAL] ' : ''}Episode ${ep.episode}: ${ep.return.toFixed(2)} - Click to view details`}
              >
                {ep.isEval && <span className="mr-0.5">E</span>}
                {ep.return >= 0 ? '+' : ''}{ep.return.toFixed(1)}
              </button>
            ))
          ) : (
            <span className="text-xs text-[var(--text-secondary)]">-</span>
          )}
          {/* Expand button */}
          <button
            onClick={() => setShowHistoryPanel(!showHistoryPanel)}
            className={`text-xs px-1.5 py-0.5 rounded transition-colors ${
              showHistoryPanel 
                ? 'bg-[var(--accent-purple)]/30 text-[var(--accent-purple)]' 
                : 'bg-[var(--bg-tertiary)] text-[var(--text-secondary)] hover:text-[var(--text-primary)]'
            }`}
            title={showHistoryPanel ? 'Close history' : 'View all episodes'}
          >
            {showHistoryPanel ? '▲' : '▼'}
          </button>
          
          {/* History Panel */}
          {showHistoryPanel && (
            <HistoryPanel
              episodes={episodes}
              onSelectEpisode={(ep) => {
                setSelectedEpisode(ep);
                setShowHistoryPanel(false);
              }}
              onClose={() => setShowHistoryPanel(false)}
            />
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

      {/* Main content */}
      <div className="flex-1 flex flex-col overflow-hidden min-h-0">
        {/* Top row: Training info + Agents list */}
        <div className="h-56 flex overflow-hidden shrink-0 border-b border-[var(--bg-tertiary)]">
          {/* Left: Training Info */}
          <aside className="w-64 p-2 border-r border-[var(--bg-tertiary)] bg-[var(--bg-secondary)] overflow-hidden shrink-0">
            <InfoPanel state={state} />
          </aside>

          {/* Right: Agents List (expanded) */}
          <main className="flex-1 p-2 overflow-hidden flex flex-col bg-[var(--bg-secondary)]">
            <div className="flex items-center justify-between mb-1">
              <h3 className="text-xs font-semibold text-[var(--text-secondary)] uppercase">
                Agents ({state?.agentCounts.total ?? 0})
              </h3>
              <div className="flex gap-2 text-xs">
                <span className="flex items-center gap-1">
                  <span className="w-1.5 h-1.5 rounded-full bg-gray-500"></span>
                  {state?.agentCounts.pending ?? 0}
                </span>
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
            <div className="flex-1 overflow-y-auto bg-[var(--bg-tertiary)]/30 rounded p-1.5">
              <AgentGrid
                agents={allAgents}
                selectedAgentId={selectedAgentId}
                onSelectAgent={setSelectedAgentId}
              />
            </div>
          </main>
        </div>

        {/* Middle row: Agent Detail (3 columns) */}
        <div className="h-80 p-2 border-b border-[var(--bg-tertiary)] bg-[var(--bg-secondary)] shrink-0" style={{ overflow: 'visible' }}>
          <AgentPanel
            agent={selectedAgent}
            nowSec={state?.nowSec ?? 0}
            debugLogs={debugLogs}
            onHoverTimelineNode={setHoveredTimelineNode}
          />
        </div>

        {/* Bottom section: Map */}
        <div className="flex-1 min-h-0 bg-[var(--bg-secondary)] p-2 overflow-hidden">
          <div className="w-full h-full bg-[var(--bg-primary)] rounded overflow-hidden">
            <MapView
              airport={airport}
              agents={mapAgents}
              selectedAgentId={selectedAgentId}
              onSelectAgent={setSelectedAgentId}
              showWaypoints={settings.showWaypoints}
              speed={speedValue}
              highlightedNodeId={hoveredTimelineNode}
              episode={state?.metrics.episode ?? 0}
            />
          </div>
        </div>
      </div>

      {/* Episode Modal */}
      {selectedEpisode && (
        <EpisodeModal
          episode={selectedEpisode}
          onClose={() => setSelectedEpisode(null)}
        />
      )}
    </div>
  );
}

export default App;
