/**
 * Action utilities for handling indexed action names.
 * 
 * The backend now sends indexed actions like "food_0", "food_1", "food_2"
 * for choice actions. This utility extracts the base action name for display.
 */

/**
 * Extracts the base action name from an indexed action.
 * e.g., "food_0" -> "food", "bench_2" -> "bench", "wait" -> "wait"
 */
export function getBaseAction(action: string): string {
  // Check if action ends with _N where N is a digit
  const match = action.match(/^(.+)_(\d)$/);
  if (match) {
    return match[1];
  }
  return action;
}

/**
 * Extracts the candidate index from an indexed action.
 * e.g., "food_0" -> 0, "bench_2" -> 2, "wait" -> null
 */
export function getActionIndex(action: string): number | null {
  const match = action.match(/^.+_(\d)$/);
  if (match) {
    return parseInt(match[1], 10);
  }
  return null;
}

/**
 * Checks if an action is an indexed choice action.
 */
export function isIndexedAction(action: string): boolean {
  return /^.+_\d$/.test(action);
}

// Action display information
export interface ActionDisplayInfo {
  icon: string;
  color: string;
  label: string;
}

// Base action info lookup (without index suffix)
const ACTION_INFO: Record<string, ActionDisplayInfo> = {
  // Consumption (warm spectrum)
  food: { icon: '🍔', color: '#f97316', label: 'Eating' },           // Orange-500 (brighter)
  drink: { icon: '🥤', color: '#0891b2', label: 'Drinking' },        // Cyan-600
  // Bathroom (distinct hues)
  pee: { icon: '🚽', color: '#c026d3', label: 'Bathroom' },          // Fuchsia-600
  poo: { icon: '💩', color: '#d97706', label: 'Bathroom' },          // Amber-600 (brighter)
  // Rest/Recovery (purple-blue spectrum)
  bench: { icon: '💺', color: '#7c3aed', label: 'Resting' },         // Violet-600
  calm: { icon: '🧘', color: '#14b8a6', label: 'Calming' },          // Teal-500 (brighter)
  wait: { icon: '⏳', color: '#9ca3af', label: 'Waiting' },          // Gray-400
  // Social (pink spectrum)
  social: { icon: '💬', color: '#db2777', label: 'Socializing' },    // Pink-600
  talk_to_passenger: { icon: '🗣️', color: '#f472b6', label: 'Chatting' }, // Pink-400
  // Vices
  smoke: { icon: '🚬', color: '#64748b', label: 'Smoking' },         // Slate-500 (smoke gray)
  // Stage progression
  enter_airport: { icon: '🚪', color: '#22c55e', label: 'Entering' },
  checkin: { icon: '🎫', color: '#a3e635', label: 'Checking in' },
  security_entry: { icon: '🔐', color: '#f59e0b', label: 'Security' },
  board: { icon: '🛫', color: '#6366f1', label: 'Boarding' },
  // Incidents (system-forced)
  incident_pee: { icon: '😳', color: '#facc15', label: 'Pee Accident' },
  incident_poo: { icon: '😱', color: '#dc2626', label: 'Poo Accident' },
  incident_collapse: { icon: '😵', color: '#1e3a8a', label: 'Collapsed' },
};

/**
 * Gets display info for an action (handles indexed actions).
 */
export function getActionDisplayInfo(action: string): ActionDisplayInfo {
  const baseAction = getBaseAction(action);
  return ACTION_INFO[baseAction] || { icon: '❓', color: '#9ca3af', label: action };
}

/**
 * Gets just the icon for an action.
 */
export function getActionIcon(action: string): string {
  return getActionDisplayInfo(action).icon;
}

/**
 * Gets stage-specific info for stage progression actions.
 */
export function getProgressInfoByStage(stage?: string): ActionDisplayInfo {
  switch (stage) {
    case 'to_checkin':
      return { icon: '🚪', color: '#22c55e', label: 'Entered' };
    case 'to_security':
      return { icon: '🎫', color: '#a3e635', label: 'Checked-in' };
    case 'to_gate':
      return { icon: '🔐', color: '#f59e0b', label: 'Through Security' };
    case 'done':
      return { icon: '🛫', color: '#6366f1', label: 'Boarded' };
    default:
      return { icon: '🚶', color: '#3b82f6', label: 'Moving' };
  }
}

