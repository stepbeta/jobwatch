import { fmtDateTime } from '../../format'
import { EditViewEditor } from '../../components/EditViewEditor'
import type { SnapshotDiff, SnapshotOrigin, SnapshotSummary } from '../../types'

function diffPrefix(op: 'equal' | 'added' | 'removed'): string {
  if (op === 'added') return '+'
  if (op === 'removed') return '−'
  return ' '
}

function originLabel(origin: SnapshotOrigin): string {
  return origin === 'manual' ? 'Manual' : 'Scan'
}

// Presentational section: the collapsible description with its version
// navigation, diff and edit flow. Every handler and the selected version live
// in OfferPage.
export function OfferDescription({
  snapshotCount,
  snapshots,
  activeSnapshot,
  activeIndex,
  previousSnapshot,
  selectedText,
  selectedTextReady,
  textLoading,
  diffLoading,
  selectedDiff,
  editingDescription,
  setEditingDescription,
  descriptionDraft,
  setDescriptionDraft,
  savingDescription,
  saveDescription,
  startDescriptionEdit,
  setSelectedSnapshotID,
}: {
  snapshotCount: number
  snapshots: SnapshotSummary[]
  activeSnapshot: SnapshotSummary | undefined
  activeIndex: number
  previousSnapshot: SnapshotSummary | undefined
  selectedText: string
  selectedTextReady: boolean
  textLoading: boolean
  diffLoading: boolean
  selectedDiff: SnapshotDiff | undefined
  editingDescription: boolean
  setEditingDescription: (editing: boolean) => void
  descriptionDraft: string
  setDescriptionDraft: (text: string) => void
  savingDescription: boolean
  saveDescription: () => void
  startDescriptionEdit: () => void
  setSelectedSnapshotID: (id: number) => void
}) {
  return (
    <details className="panel snapshot" id="description">
      <summary>
        Description ({snapshotCount} version{snapshotCount === 1 ? '' : 's'})
      </summary>
      {snapshots.length > 0 && activeSnapshot ? (
        <div className="snapshot-viewer">
          <div className="snapshot-head">
            <div className="snapshot-title">
              <strong>
                Version {activeIndex + 1} of {snapshots.length}
              </strong>
              <span className="muted small">{fmtDateTime(activeSnapshot.captured_at)}</span>
              <span className={`origin-badge origin-${activeSnapshot.origin}`}>
                {originLabel(activeSnapshot.origin)}
              </span>
            </div>
            <div className="snapshot-nav">
              <button
                type="button"
                aria-label="Older version"
                title="Older version"
                disabled={activeIndex <= 0}
                onClick={() => setSelectedSnapshotID(snapshots[activeIndex - 1].id)}
              >
                «
              </button>
              <select
                aria-label="Version"
                value={activeSnapshot.id}
                onChange={(e) => setSelectedSnapshotID(Number(e.target.value))}
              >
                {snapshots.map((s, i) => (
                  <option key={s.id} value={s.id}>
                    Version {i + 1} / {snapshots.length} — {originLabel(s.origin)}
                  </option>
                ))}
              </select>
              <button
                type="button"
                aria-label="Newer version"
                title="Newer version"
                disabled={activeIndex >= snapshots.length - 1}
                onClick={() => setSelectedSnapshotID(snapshots[activeIndex + 1].id)}
              >
                ›
              </button>
            </div>
          </div>

          {editingDescription ? (
            <div className="stack">
              <EditViewEditor
                value={descriptionDraft}
                onChange={setDescriptionDraft}
                editLabel="Description"
                placeholder="paste or edit the description"
                rows={12}
                viewEmptyText="No description yet."
                renderView={(text) => <pre>{text}</pre>}
              />
              <div className="actions">
                <button
                  type="button"
                  className="primary"
                  disabled={savingDescription}
                  onClick={() => saveDescription()}
                >
                  {savingDescription ? 'Saving…' : 'Save'}
                </button>
                <button
                  type="button"
                  disabled={savingDescription}
                  onClick={() => setEditingDescription(false)}
                >
                  Cancel
                </button>
              </div>
              <p className="muted small">
                Saving appends a manual snapshot and selects it. Clearing the text stores an empty
                description.
              </p>
            </div>
          ) : (
            <>
              {textLoading || !selectedTextReady ? (
                <p className="muted" aria-busy="true">
                  Loading version…
                </p>
              ) : selectedText.trim() !== '' ? (
                <pre>{selectedText}</pre>
              ) : (
                <p className="muted">No description yet.</p>
              )}
              <button type="button" onClick={startDescriptionEdit} disabled={!selectedTextReady}>
                {selectedText.trim() === '' ? 'Add description' : 'Edit description'}
              </button>
            </>
          )}

          {!editingDescription &&
            (previousSnapshot ? (
              <div className="diff-wrap">
                <div className="muted small">
                  Changes from version {activeIndex} ({originLabel(previousSnapshot.origin)},{' '}
                  {fmtDateTime(previousSnapshot.captured_at)}) to version {activeIndex + 1} (
                  {originLabel(activeSnapshot.origin)}, {fmtDateTime(activeSnapshot.captured_at)})
                </div>
                {diffLoading && !selectedDiff ? (
                  <p className="muted small" aria-busy="true">
                    Loading diff…
                  </p>
                ) : selectedDiff ? (
                  <div className="diff">
                    {selectedDiff.lines.map((line, i) => (
                      <div key={i} className={`diff-line diff-${line.op}`}>
                        <span className="diff-mark">{diffPrefix(line.op)}</span>
                        {line.text || ' '}
                      </div>
                    ))}
                  </div>
                ) : null}
              </div>
            ) : (
              <p className="muted small">First captured version — no earlier version to diff against.</p>
            ))}
        </div>
      ) : (
        <>
          <p className="muted">No description captured.</p>
          <button type="button" onClick={startDescriptionEdit}>
            Add description
          </button>
        </>
      )}
    </details>
  )
}
