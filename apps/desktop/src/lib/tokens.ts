import type { BadgeTone } from '../components/ui/primitives'
import type { AssignmentStatus, BranchStatus, FileStatus } from '../types/workspace'

/**
 * Single source of truth for status → colour mapping.
 * Always use these instead of picking a badge tone by hand, so the same status
 * looks the same on every page. See docs/Tech/Design.md, "Status language".
 */
export const FILE_STATUS_TONE: Record<FileStatus, BadgeTone> = {
  Current: 'ok',
  'On demand': 'neutral',
  'Needs review': 'warn',
  Superseded: 'lav',
}

export const ASSIGNMENT_STATUS_TONE: Record<AssignmentStatus, BadgeTone> = {
  'Needs review': 'lav',
  'In progress': 'brand',
  Approved: 'ok',
}

export const BRANCH_STATUS_TONE: Record<BranchStatus, BadgeTone> = {
  'Ready for review': 'brand',
  Running: 'neutral',
  Conflict: 'bad',
  Merged: 'ok',
  Discarded: 'neutral',
}

/** Colour per transfer source, in the order sources are listed (LAN, WAN, S3/R2, relay). */
export const SOURCE_SWATCH = ['bg-brand-700', 'bg-brand-500', 'bg-brand-300', 'bg-[#9FB8F5]']
