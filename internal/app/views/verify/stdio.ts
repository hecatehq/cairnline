// Exercise the packaged server with a schema-validating SDK, including empty lists.
import assert from "node:assert/strict";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { Client } from "@modelcontextprotocol/sdk/client/index.js";
import { StdioClientTransport } from "@modelcontextprotocol/sdk/client/stdio.js";

const client = new Client({ name: "distribution-check", version: "1" });
const command = process.argv[2];
if (!command) throw new Error("Specify a Cairnline binary");
await client.connect(new StdioClientTransport({ command }));
try {
  const { tools } = await client.listTools();
  assert.deepEqual(tools, (await client.listTools()).tools);
  const call = async (name: string, args: Record<string, unknown>) => {
    const result = await client.callTool({ name, arguments: args });
    assert.ok(!result.isError, JSON.stringify(result.content));
    assert.ok(result.structuredContent);
    return result.structuredContent as Record<string, unknown>;
  };
  const create = async (name: string, args: Record<string, unknown>) => {
    const { id } = await call(name, args);
    assert.ok(typeof id === "string" && id);
    return id;
  };
  assert.deepEqual((await call("projects.list", {})).items, []);
  const project_id = await create("projects.create", { name: "SDK smoke" });
  const role_id = await create("roles.create", { project_id, name: "Review" });
  const work_item_id = await create("work_items.create", { project_id, title: "Verify release" });
  const work = { project_id, work_item_id };
  for (const tool of tools.filter(
    (t) => t.name.endsWith(".list") || t.name === "assignments.next",
  )) {
    const args = Object.fromEntries(
      (tool.inputSchema.required ?? []).map((k) => [k, work[k as keyof typeof work]]),
    );
    assert.ok(Array.isArray((await call(tool.name, args)).items), tool.name);
  }
  const assignment_id = await create("assignments.create", {
    ...work,
    role_id,
    execution_mode: "mcp_pull",
  });
  const next = await call("assignments.next", { project_id });
  assert.ok(Array.isArray(next.items) && next.items[0]?.id === assignment_id);
  const assignment = { project_id, assignment_id };
  const { claim } = await call("assignments.claim", { ...assignment, claimed_by: "sdk" });
  const claim_id = (claim as { id: string }).id;
  await call("assignments.context", assignment);
  await call("assignments.update_status", { ...assignment, claim_id, status: "running" });
  await create("evidence.record", { ...work, assignment_id, title: "Test", body: "Checked" });
  await call("assignments.complete", { ...assignment, claim_id, status: "completed" });
  assert.equal((await call("work_items.closeout_readiness", work)).ready, true);
  const uri = "ui://cairnline/project-status";
  assert.equal(
    tools.filter((t) => (t._meta?.ui as { resourceUri?: string })?.resourceUri === uri).length,
    3,
  );
  const [view] = (await client.readResource({ uri })).contents;
  assert.equal(view.mimeType, "text/html;profile=mcp-app");
  assert.match(String(view.text), /cairnline-views-src-sha256/);
  // Optional cross-repository replay fixture, generated only from this
  // disposable in-memory project. Never capture an operator's database.
  if (process.argv[3]) {
    const name = "projects.operations_brief";
    const tool = tools.find((entry) => entry.name === name);
    assert.ok(tool);
    const result = await client.callTool({ name, arguments: { project_id } });
    assert.ok(!result.isError);
    await Bun.write(
      process.argv[3],
      JSON.stringify({
        html: view.text,
        mime_type: view.mimeType,
        resource_uri: uri,
        resource_meta: view._meta,
        tool_name: name,
        tool_input: { project_id },
        tool_input_schema: tool.inputSchema,
        tool_meta: tool._meta,
        tool_result: result,
      }),
    );
  }
} finally {
  await client.close();
}

// Use separate processes and database connections. This catches catalog
// mistakes as well as a lost race between discovery and the SQLite write.
const directory = mkdtempSync(join(tmpdir(), "cairnline-sdk-"));
const clients: Client[] = [];
async function start(...args: string[]) {
  const c = new Client({ name: "scoped-check", version: "1" });
  clients.push(c);
  await c.connect(
    new StdioClientTransport({ command, args: ["-db", join(directory, "project.db"), ...args] }),
  );
  const { tools } = await c.listTools();
  if (args.length)
    assert.ok(
      !tools.some((t) => t.name === "projects.delete" || t.name === "assignments.recover_claim"),
    );
  return c;
}

async function scopedCall(c: Client, name: string, args: Record<string, unknown> = {}) {
  const data = await c.callTool({ name, arguments: args });
  assert.ok(!data.isError, JSON.stringify(data.content));
  assert.ok(data.structuredContent);
  return data.structuredContent;
}

try {
  const operator = await start();
  const { id: project_id } = await scopedCall(operator, "projects.create", { name: "SDK project" });
  assert.ok(typeof project_id === "string");
  const { id: role_id } = await scopedCall(operator, "roles.create", { project_id, name: "Staff" });
  const { id: work_item_id } = await scopedCall(operator, "work_items.create", {
    project_id,
    title: "Review",
  });
  const { id: assignment_id } = await scopedCall(operator, "assignments.create", {
    project_id,
    work_item_id,
    role_id,
    execution_mode: "mcp_pull",
  });
  const observer = await start("-profile", "observer", "-project", project_id);
  const reviewer = await start("-profile", "reviewer", "-project", project_id);
  assert.equal((await scopedCall(observer, "projects.health")).project_id, project_id);
  const workers = [];
  for (const name of ["amy", "ben"])
    workers.push(await start("-profile", "worker", "-project", project_id, "-worker", name));
  const claims = await Promise.all(workers.map((w) => scopedCall(w, "assignments.claim_next")));
  const winner = claims.findIndex((r) => Array.isArray(r.items) && r.items.length === 1);
  assert.ok(winner >= 0);
  assert.deepEqual(claims[1 - winner]?.items, []);
  const w = workers[winner]!;
  const [claimed] = claims[winner]!.items as { id: string; claim: { id: string } }[];
  assert.equal(claimed?.id, assignment_id);
  const a = { assignment_id, claim_id: claimed!.claim.id };
  await scopedCall(w, "assignments.context", a);
  await scopedCall(w, "assignments.update_status", { ...a, status: "running" });
  const close = { project_id, id: work_item_id, status: "done" };
  assert.equal(
    (await operator.callTool({ name: "work_items.update", arguments: close })).isError,
    true,
  );
  const evidence = await scopedCall(w, "evidence.record", {
    ...a,
    work_item_id,
    title: "Outcome",
    body: "Checked",
  });
  assert.equal(evidence.trust_label, "agent_reported");
  await scopedCall(w, "assignments.update_status", { ...a, status: "awaiting_review" });
  await scopedCall(reviewer, "reviews.record", {
    work_item_id,
    assignment_id,
    verdict: "approved",
    body: "Checked evidence",
  });
  await scopedCall(w, "assignments.complete", { ...a, status: "completed" });
  assert.equal(
    (await scopedCall(observer, "work_items.closeout_readiness", { work_item_id })).ready,
    true,
  );
  const closed = await scopedCall(operator, "work_items.update", close);
  assert.equal(
    (await scopedCall(operator, "work_items.update", close)).updated_at,
    closed.updated_at,
  );
} finally {
  await Promise.all(clients.map((c) => c.close()));
  rmSync(directory, { recursive: true, force: true });
}
