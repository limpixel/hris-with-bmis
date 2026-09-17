export type BugReportField = 'title' | 'description'

export type BugReportInput = Record<BugReportField, string>

export type CreateBugReportResult =
  | { status: 'created'; id: string }
  | { status: 'invalid'; fieldErrors: Partial<Record<BugReportField, string>> }
  | { status: 'disabled' }
  | { status: 'failed'; message: string; requestId: string | null }
