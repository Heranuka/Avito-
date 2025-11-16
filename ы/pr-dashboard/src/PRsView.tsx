import { useState } from "react";
import type { PullRequest } from "./api";
import { api } from "./api";
import { useField, Section } from "./App";

export function PRsView() {
  const t = useField(""); // title
  const a = useField(""); // author_id
  const prId = useField("");
  const updTitle = useField("");
  const updNeed = useField("false");
  const [created, setCreated] = useState<PullRequest | null>(null);
  const [loaded, setLoaded] = useState<PullRequest | null>(null);
  const [error, setError] = useState<string>("");

  async function create() {
    setError("");
    try {
      const pr = await api.createPR(t.v, a.v);
      setCreated(pr);
    } catch (e: any) { setError(e.message); }
  }
  async function load() {
    setError("");
    try { setLoaded(await api.getPR(prId.v)); } catch (e: any) { setError(e.message); }
  }
  async function update() {
    setError("");
    try {
      const patch: any = {};
      if (updTitle.v) patch.title = updTitle.v;
      if (updNeed.v) patch.need_more_reviewers = updNeed.v === "true";
      setLoaded(await api.updatePR(prId.v, patch));
    } catch (e: any) { setError(e.message); }
  }
  async function merge() {
    setError("");
    try { setLoaded(await api.mergePR(prId.v)); } catch (e: any) { setError(e.message); }
  }

  // reviewers
  const revPR = useField("");
  const revAdd = useField("");
  const [reviewers, setReviewers] = useState<any[]>([]);
  const [revCount, setRevCount] = useState<number>(0);

  async function listReviewers() { setError(""); try { setReviewers(await api.listReviewers(revPR.v)); } catch (e:any){ setError(e.message);} }
  async function countReviewers() { setError(""); try { setRevCount((await api.countReviewers(revPR.v)).count); } catch (e:any){ setError(e.message);} }
  async function addReviewer() { setError(""); try { await api.addReviewer(revPR.v, revAdd.v); await listReviewers(); await countReviewers(); } catch (e:any){ setError(e.message);} }
  async function removeReviewer(id: string) { setError(""); try { await api.removeReviewer(revPR.v, id); await listReviewers(); await countReviewers(); } catch (e:any){ setError(e.message);} }

  return (
    <>
      <Section title="Create PR">
        <input placeholder="title" {...t.bind} />
        <input placeholder="author_id (user UUID)" {...a.bind} />
        <button onClick={create}>Create</button>
        {created && <pre>{JSON.stringify(created, null, 2)}</pre>}
      </Section>

      <Section title="Get / Update / Merge PR">
        <input placeholder="pr id" {...prId.bind} />
        <button onClick={load}>Get</button>
        <input placeholder="new title" {...updTitle.bind} />
        <select {...updNeed.bind}>
          <option value="false">need_more_reviewers=false</option>
          <option value="true">need_more_reviewers=true</option>
        </select>
        <button onClick={update}>Update</button>
        <button onClick={merge}>Merge</button>
        {loaded && <pre>{JSON.stringify(loaded, null, 2)}</pre>}
      </Section>

      <Section title="Reviewers">
        <input placeholder="pr id" {...revPR.bind} />
        <input placeholder="reviewer_id (user UUID)" {...revAdd.bind} />
        <button onClick={addReviewer}>Add reviewer</button>
        <button onClick={listReviewers}>List</button>
        <button onClick={countReviewers}>Count</button>
        <div>count: {revCount}</div>
        <ul>
          {reviewers.map((r) => (
            <li key={r.reviewer_id}>
              {r.reviewer_id}
              <button onClick={() => removeReviewer(r.reviewer_id)} style={{ marginLeft: 8 }}>Remove</button>
            </li>
          ))}
        </ul>
      </Section>

      {error && <p style={{ color: "red" }}>{error}</p>}
    </>
  );
}
