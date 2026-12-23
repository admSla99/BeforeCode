// Decide is what the Inbox needs to decide its items itself (#265): record
// an answer or a skip, and take the two Gates of the app. submitted holds the
// Short IDs of the drafts submitted from the Inbox in this window, so that
// the same item offers Approve under Self-approval. Each call rejects with
// bfc's refusal.
export type Decide = {
  submitted: string[];
  answer: (id: string, body: string) => Promise<void>;
  skip: (id: string) => Promise<void>;
  submit: (shortId: string) => Promise<void>;
  approve: (shortId: string) => Promise<void>;
};
