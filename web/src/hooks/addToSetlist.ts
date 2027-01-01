import { createContext } from 'react'
import type { Song } from '../api'

/**
 * Opens the picker that adds a library song to a setlist; null where setlists
 * cannot be edited, so that nothing is offered.
 */
export const AddToSetlist = createContext<((song: Song) => void) | null>(null)
