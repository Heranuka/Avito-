import { useState } from "react";
import type { PullRequest, ReassignResponse } from "./api";
import { api } from "./api";
import { useField, Section } from "./App";

export function PRsView() {
  const t = useField(""); // pull_request_name
  const a = useField(""); // author_id

  const prIdMerge = useField(""); // для merge
  const prIdReassign = useField(""); // для reassign
  const oldReviewer = useField(""); // old_user_id

  const [created, setCreated] = useState<PullRequest | null>(null);
  const [merged, setMerged] = useState<PullRequest | null>(null);
  const [reassigned, setReassigned] = useState<ReassignResponse | null>(null);
  const [error, setError] = useState<string>("");

  async function create() {
    setError("");
    setCreated(null);
    try {
      const pr = await api.createPR(t.v, a.v);
      setCreated(pr);
    } catch (e: any) {
      setError(e.message);
    }
  }

  async function merge() {
    setError("");
    setMerged(null);
    try {
      const pr = await api.mergePR(prIdMerge.v);
      setMerged(pr);
    } catch (e: any) {
      setError(e.message);
    }
  }

  async function reassign() {
    setError("");
    setReassigned(null);
    try {
      const resp = await api.reassignPR(prIdReassign.v, oldReviewer.v);
      setReassigned(resp);
    } catch (e: any) {
      setError(e.message);
    }
  }

  return (
    <>
      <Section title="Create PR">
        <input placeholder="pull_request_name" {...t.bind} />
        <input placeholder="author_id (user UUID)" {...a.bind} />
        <button onClick={create}>Create</button>
        {created && <pre>{JSON.stringify(created, null, 2)}</pre>}
      </Section>

      <Section title="Merge PR">
        <input placeholder="pull_request_id" {...prIdMerge.bind} />
        <button onClick={merge}>Merge</button>
        {merged && <pre>{JSON.stringify(merged, null, 2)}</pre>}
      </Section>

      <Section title="Reassign reviewer">
        <input placeholder="pull_request_id" {...prIdReassign.bind} />
        <input placeholder="old_user_id (current reviewer UUID)" {...oldReviewer.bind} />
        <button onClick={reassign}>Reassign</button>
        {reassigned && <pre>{JSON.stringify(reassigned, null, 2)}</pre>}
      </Section>

      {error && <p style={{ color: "red" }}>{error}</p>}
    </>
  );
}
