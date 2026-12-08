import type { FormEvent } from 'react'
import { ActionIcon } from '../../components/icons'
import type { Contact } from '../../types'

export interface EditingContact {
  id: number
  name: string
  role: string
  link: string
}

// Presentational section: the contact list, its inline editor and the add row.
// Editing state and handlers stay in OfferPage.
export function OfferContacts({
  contacts,
  contactOpen,
  setContactOpen,
  contactName,
  setContactName,
  contactRole,
  setContactRole,
  contactLink,
  setContactLink,
  addingContact,
  addContact,
  editingContact,
  setEditingContact,
  savingContact,
  saveContact,
  startContactEdit,
  deleteContact,
  collapsed,
}: {
  contacts: Contact[]
  contactOpen: boolean
  setContactOpen: (open: boolean) => void
  contactName: string
  setContactName: (value: string) => void
  contactRole: string
  setContactRole: (value: string) => void
  contactLink: string
  setContactLink: (value: string) => void
  addingContact: boolean
  addContact: (e: FormEvent) => void
  editingContact: EditingContact | null
  setEditingContact: (contact: EditingContact | null) => void
  savingContact: boolean
  saveContact: (e: FormEvent) => void
  startContactEdit: (c: Contact) => void
  deleteContact: (c: Contact) => void
  collapsed: boolean
}) {
  return (
    <details className="panel contacts span-6" id="contacts" open={collapsed ? undefined : true}>
      <summary>
        <div className="section-head">
          <h2>Contacts</h2>
          <div className="documents-meta">
            <span className="muted">
              {contacts.length} contact{contacts.length === 1 ? '' : 's'}
            </span>
            {contacts.length > 0 && !contactOpen && (
              <button
                type="button"
                className="icon-button"
                aria-label="Add another contact"
                title="Add another contact"
                onClick={() => setContactOpen(true)}
              >
                <ActionIcon name="plus" />
              </button>
            )}
          </div>
        </div>
      </summary>
      <p className="muted small">
        People you talk to about this offer. The link must be an absolute http, https, mailto or
        tel address; it is shown as a link and never fetched by JobWatch.
      </p>
      {contacts.length === 0 ? (
        <p className="empty">No contact yet.</p>
      ) : (
        <div className="contacts-list">
          {contacts.map((c) => (
            <article className="contact" key={c.id}>
              {editingContact?.id === c.id ? (
                <form className="contact-edit" onSubmit={(e) => saveContact(e)}>
                  <label>
                    Contact name
                    <input
                      aria-label="Edit contact name"
                      value={editingContact.name}
                      onChange={(e) =>
                        setEditingContact({ ...editingContact, name: e.target.value })
                      }
                      required
                    />
                  </label>
                  <label>
                    Contact role
                    <input
                      aria-label="Edit contact role"
                      value={editingContact.role}
                      onChange={(e) =>
                        setEditingContact({ ...editingContact, role: e.target.value })
                      }
                      placeholder="Recruiter, hiring manager…"
                    />
                  </label>
                  <label>
                    Contact link
                    <input
                      aria-label="Edit contact link"
                      value={editingContact.link}
                      onChange={(e) =>
                        setEditingContact({ ...editingContact, link: e.target.value })
                      }
                      placeholder="https://, mailto: or tel:"
                    />
                  </label>
                  <div className="actions">
                    <button type="submit" className="primary" disabled={savingContact}>
                      {savingContact ? 'Saving…' : 'Save contact'}
                    </button>
                    <button
                      type="button"
                      onClick={() => setEditingContact(null)}
                      disabled={savingContact}
                    >
                      Cancel
                    </button>
                  </div>
                </form>
              ) : (
                <>
                  <div className="contact-head">
                    <strong>{c.name}</strong>
                    {c.role && <span className="muted small">{c.role}</span>}
                  </div>
                  {c.link && (
                    <a className="contact-link" href={c.link} rel="noreferrer">
                      {c.link}
                    </a>
                  )}
                  <div className="actions">
                    <button
                      type="button"
                      className="icon-button"
                      aria-label={`Edit ${c.name}`}
                      title={`Edit ${c.name}`}
                      onClick={() => startContactEdit(c)}
                    >
                      <ActionIcon name="edit" />
                    </button>
                    <button
                      type="button"
                      className="icon-button danger"
                      aria-label={`Delete ${c.name}`}
                      title={`Delete ${c.name}`}
                      onClick={() => deleteContact(c)}
                    >
                      <ActionIcon name="trash" />
                    </button>
                  </div>
                </>
              )}
            </article>
          ))}
        </div>
      )}
      {(contacts.length === 0 || contactOpen) && (
        <form className="contact-add" onSubmit={(e) => addContact(e)}>
          <label>
            Contact name
            <input
              aria-label="New contact name"
              value={contactName}
              onChange={(e) => setContactName(e.target.value)}
              required
            />
          </label>
          <label>
            Contact role
            <input
              aria-label="New contact role"
              value={contactRole}
              onChange={(e) => setContactRole(e.target.value)}
              placeholder="Recruiter, hiring manager…"
            />
          </label>
          <label>
            Contact link
            <input
              aria-label="New contact link"
              value={contactLink}
              onChange={(e) => setContactLink(e.target.value)}
              placeholder="https://, mailto: or tel:"
            />
          </label>
          <button type="submit" className="primary" disabled={addingContact}>
            {addingContact ? 'Adding…' : 'Add contact'}
          </button>
        </form>
      )}
    </details>
  )
}
