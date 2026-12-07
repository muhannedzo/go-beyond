"use strict";

// ---------------------------------------------------------------------------
// Small HTTP + DOM helpers
// ---------------------------------------------------------------------------

const $ = (sel) => document.querySelector(sel);
const $$ = (sel) => Array.from(document.querySelectorAll(sel));

const skillState = {
  skills: [],
  byId: new Map(),
  nameIndex: new Map(),
  goals: [],
  profile: {},
  gap: {},
  path: {},
};

async function api(method, url, body) {
  const opts = { method, headers: {} };
  if (body !== undefined) {
    opts.headers["Content-Type"] = "application/json";
    opts.body = JSON.stringify(body);
  }
  const res = await fetch(url, opts);
  const text = await res.text();
  const data = text ? JSON.parse(text) : null;
  if (!res.ok) throw new Error((data && data.error) || res.statusText);
  return data;
}

let toastTimer = null;
function toast(msg, kind) {
  const el = $("#toast");
  el.textContent = msg;
  el.className = "toast show" + (kind === "error" ? " error" : "");
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { el.className = "toast"; }, 2600);
}

function escapeHtml(s) {
  return String(s == null ? "" : s).replace(/[&<>"']/g, (c) => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;",
  }[c]));
}

const skillName = (id) => {
  const s = skillState.byId.get(id);
  return s ? s.name : "#" + id;
};

// Resolve a skill by the name typed into an input; returns the id or null.
function resolveSkill(input) {
  const raw = input.value.trim();
  if (!raw) return null;
  const s = skillState.byId.get(Number(raw));
  if (s) return s.id;
  return skillState.nameIndex.get(raw.toLowerCase()) ?? null;
}

// ---------------------------------------------------------------------------
// Rendering
// ---------------------------------------------------------------------------

function renderAgentChip(mode) {
  const chip = $("#agent-chip");
  const isLLM = mode === "llm";
  chip.textContent = "agent: " + (isLLM ? "LLM" : "fallback");
  chip.className = "chip " + (isLLM ? "ok" : "warn");
}

function renderProfile() {
  const p = skillState.profile;
  if ($("#profile-name") !== document.activeElement) {
    $("#profile-name").value = p.name || "";
  }
  const box = $("#profile-skills");
  const skills = p.skills || [];
  if (!skills.length) {
    box.innerHTML = '<p class="hint">No skills yet. Add what you already know.</p>';
    return;
  }
  box.innerHTML = skills.map((sl) => `
    <div class="item mini">
      <span class="grow name">${escapeHtml(skillName(sl.skill_id))}</span>
      <label class="meta">Lv
        <input type="number" min="1" max="5" value="${sl.level}" data-level="${sl.skill_id}">
      </label>
      <label class="meta">yrs
        <input type="number" min="0" step="0.5" value="${sl.years}" data-years="${sl.skill_id}">
      </label>
      <button class="btn ghost small" data-skill-remove="${sl.skill_id}" title="Remove">&times;</button>
    </div>`).join("");
}

function renderGoal() {
  const goal = skillState.profile.goal || {};
  if ($("#goal-title") !== document.activeElement) {
    $("#goal-title").value = goal.title || "";
  }
  if ($("#goal-notes") !== document.activeElement) {
    $("#goal-notes").value = goal.notes || "";
  }
  const targets = goal.target_skills || [];
  const box = $("#goal-targets");
  box.innerHTML = targets.length
    ? targets.map((id) => `
      <span class="chip-removable">${escapeHtml(skillName(id))}
        <button data-target-remove="${id}" title="Remove">&times;</button>
      </span>`).join("")
    : '<p class="hint">No target skills. Pick a template above or add skills.</p>';
}

function gapMeta(it) {
  const parts = [];
  if (it.required_by) parts.push("needs " + escapeHtml(it.required_by));
  parts.push("level " + it.current_level + "/" + it.required_level);
  return parts.join(" &middot; ");
}

function renderGap() {
  const gap = skillState.gap;
  const missing = gap.missing || [];
  const box = $("#gap-list");
  if (!missing.length) {
    box.innerHTML = '<p class="hint">No gaps detected. Either you are ready, or the goal has no target skills yet.</p>';
  } else {
    box.innerHTML = missing.map((it) => `
      <div class="item">
        <span class="badge ${it.kind}">${it.kind}</span>
        <span class="grow">
          <span class="name">${escapeHtml(it.name)}</span>
          <span class="meta" style="display:block">${gapMeta(it)}</span>
        </span>
        <button class="btn ghost small" data-gap-remove="${it.skill_id}">Remove</button>
      </div>`).join("");
  }
  const covered = gap.covered || [];
  if (covered.length) {
    box.insertAdjacentHTML("beforeend",
      `<p class="hint">Already covered: ${covered.map((c) => escapeHtml(c.name)).join(", ")}</p>`);
  }
}

function renderPath() {
  const path = skillState.path;
  const nextBox = $("#path-next");
  const steps = path.steps || [];
  if (!steps.length) {
    nextBox.innerHTML = "";
    $("#path-list").innerHTML = '<p class="hint">No path steps. Add a goal with target skills to generate a path.</p>';
    return;
  }
  nextBox.innerHTML = path.next_step
    ? `<div class="item">
         <span class="badge next">next</span>
         <span class="grow">
           <span class="name">${escapeHtml(path.next_step.name)}</span>
           <span class="meta" style="display:block">${escapeHtml(path.next_step.rationale)}</span>
         </span>
         <button class="btn primary small" data-complete="${path.next_step.skill_id}" data-done="true">Mark done</button>
       </div>`
    : '<div class="item"><span class="badge done">done</span><span class="grow name">All steps complete. Goal reached!</span></div>';

  $("#path-list").innerHTML = steps.map((st) => `
    <div class="item ${st.status === "done" ? "done" : ""}">
      <span class="badge ${st.status}">${st.status}</span>
      <span class="grow">
        <span class="name">${st.order}. ${escapeHtml(st.name)}</span>
        <span class="meta" style="display:block">${escapeHtml(st.rationale)}</span>
      </span>
      ${st.status === "done"
        ? `<button class="btn ghost small" data-complete="${st.skill_id}" data-done="false">Undo</button>`
        : `<button class="btn small" data-complete="${st.skill_id}" data-done="true">Done</button>`}
    </div>`).join("") +
    `<p class="hint">Progress: ${path.done_count}/${path.total_steps} steps complete.</p>`;
}

function renderAgent(result) {
  renderAgentChip(result.mode);
  $("#agent-reason").textContent = result.reason || "";
  if (!result.summary && !(result.advice || []).length) {
    $("#agent-output").innerHTML = '<p class="hint">No advice yet. Add a goal, then enrich.</p>';
    return;
  }
  const advice = result.advice || [];
  $("#agent-output").innerHTML =
    (result.summary ? `<p class="summary" style="grid-column:1/-1">${escapeHtml(result.summary)}</p>` : "") +
    advice.map((a) => `
      <div class="advice">
        <h4>${escapeHtml(a.name)}</h4>
        <p>${escapeHtml(a.insight)}</p>
        ${a.mini_project ? `<div class="mp">Mini project: ${escapeHtml(a.mini_project)}</div>` : ""}
      </div>`).join("");
}

function applyState(s) {
  skillState.profile = s.profile || {};
  skillState.gap = s.gap || {};
  skillState.path = s.path || {};
  renderProfile();
  renderGoal();
  renderGap();
  renderPath();
  $("#skill-count").textContent = (skillState.profile.skills || []).length + " skills";
}

// ---------------------------------------------------------------------------
// Mutations
// ---------------------------------------------------------------------------

async function saveProfile(mutate) {
  try {
    if (mutate) mutate(skillState.profile);
    const s = await api("PUT", "/api/profile", skillState.profile);
    applyState(s);
  } catch (err) {
    toast(err.message, "error");
    await refresh();
  }
}

async function post(url, body, okMsg) {
  try {
    const s = await api("POST", url, body);
    applyState(s);
    if (okMsg) toast(okMsg);
  } catch (err) {
    toast(err.message, "error");
    await refresh();
  }
}

async function refresh() {
  const s = await api("GET", "/api/state");
  applyState(s);
}

// ---------------------------------------------------------------------------
// Wiring
// ---------------------------------------------------------------------------

function populateSkillOptions(skills) {
  $("#skill-options").innerHTML = skills
    .map((s) => `<option value="${escapeHtml(s.name)}"></option>`).join("");
}

function populateGoalTemplates(goals) {
  const sel = $("#goal-template");
  sel.innerHTML = '<option value="">Custom goal…</option>' +
    goals.map((g, i) => `<option value="${i}">${escapeHtml(g.title)}</option>`).join("");
}

function wireEvents() {
  // Profile
  $("#profile-name").addEventListener("change", (e) =>
    saveProfile((p) => { p.name = e.target.value.trim(); }));

  $("#add-known").addEventListener("click", () => {
    const input = $("#known-search");
    const id = resolveSkill(input);
    if (id == null) return toast("Pick a skill from the list", "error");
    if ((skillState.profile.skills || []).some((s) => s.skill_id === id)) {
      return toast("Already in your profile");
    }
    input.value = "";
    saveProfile((p) => {
      p.skills = (p.skills || []).concat({ skill_id: id, level: 3, years: 1 });
    });
  });

  $("#profile-skills").addEventListener("click", (e) => {
    const id = e.target.getAttribute("data-skill-remove");
    if (id == null) return;
    saveProfile((p) => { p.skills = (p.skills || []).filter((s) => s.skill_id !== Number(id)); });
  });
  $("#profile-skills").addEventListener("change", (e) => {
    const lv = e.target.getAttribute("data-level");
    const yr = e.target.getAttribute("data-years");
    if (lv == null && yr == null) return;
    saveProfile((p) => {
      (p.skills || []).forEach((s) => {
        if (lv != null && s.skill_id === Number(lv)) s.level = Number(e.target.value);
        if (yr != null && s.skill_id === Number(yr)) s.years = Number(e.target.value);
      });
    });
  });

  // Goal
  $("#goal-template").addEventListener("change", (e) => {
    const idx = e.target.value;
    const goal = skillState.goals[Number(idx)];
    if (!goal) return;
    $("#goal-desc").textContent = goal.description || "";
    saveProfile((p) => {
      p.goal = p.goal || {};
      p.goal.title = goal.title;
      p.goal.type = goal.type;
      p.goal.target_skills = goal.target_skills.slice();
    });
  });

  $("#goal-title").addEventListener("change", (e) =>
    saveProfile((p) => { p.goal = p.goal || {}; p.goal.title = e.target.value.trim(); }));
  $("#goal-notes").addEventListener("change", (e) =>
    saveProfile((p) => { p.goal = p.goal || {}; p.goal.notes = e.target.value.trim(); }));

  $("#add-target").addEventListener("click", () => {
    const input = $("#target-search");
    const id = resolveSkill(input);
    if (id == null) return toast("Pick a skill from the list", "error");
    input.value = "";
    saveProfile((p) => {
      p.goal = p.goal || {};
      const t = p.goal.target_skills || [];
      if (!t.includes(id)) p.goal.target_skills = t.concat(id);
    });
  });

  $("#goal-targets").addEventListener("click", (e) => {
    const id = e.target.getAttribute("data-target-remove");
    if (id == null) return;
    saveProfile((p) => {
      p.goal.target_skills = (p.goal.target_skills || []).filter((x) => x !== Number(id));
    });
  });

  // Gap
  $("#add-gap").addEventListener("click", () => {
    const input = $("#gap-search");
    const id = resolveSkill(input);
    if (id == null) return toast("Pick a skill from the list", "error");
    input.value = "";
    post("/api/gap/add", { skill_id: id }, "Added to gap");
  });
  $("#gap-list").addEventListener("click", (e) => {
    const id = e.target.getAttribute("data-gap-remove");
    if (id == null) return;
    post("/api/gap/remove", { skill_id: Number(id) }, "Removed from gap");
  });

  // Path
  $("#path-list").addEventListener("click", (e) => {
    const id = e.target.getAttribute("data-complete");
    if (id == null) return;
    post("/api/path/complete", { skill_id: Number(id), done: e.target.getAttribute("data-done") === "true" });
  });
  $("#path-next").addEventListener("click", (e) => {
    const id = e.target.getAttribute("data-complete");
    if (id == null) return;
    post("/api/path/complete", { skill_id: Number(id), done: true });
  });

  // Agent
  $("#enrich-btn").addEventListener("click", async () => {
    const btn = $("#enrich-btn");
    btn.disabled = true;
    btn.textContent = "Thinking…";
    try {
      const result = await api("POST", "/api/agent/enrich", {});
      renderAgent(result);
      toast(result.mode === "llm" ? "Enriched with the LLM" : "Using fallback advice");
    } catch (err) {
      toast(err.message, "error");
    } finally {
      btn.disabled = false;
      btn.textContent = "Enrich learning path";
    }
  });
}

async function init() {
  try {
    const [skillsRes, goalsRes, health] = await Promise.all([
      api("GET", "/api/skills"),
      api("GET", "/api/goals"),
      api("GET", "/api/health"),
    ]);
    skillState.skills = skillsRes.skills || [];
    skillState.byId = new Map(skillState.skills.map((s) => [s.id, s]));
    skillState.nameIndex = new Map(skillState.skills.map((s) => [s.name.toLowerCase(), s.id]));
    skillState.goals = goalsRes.goals || [];

    populateSkillOptions(skillState.skills);
    populateGoalTemplates(skillState.goals);
    renderAgentChip(health.agent_mode);

    wireEvents();
    await refresh();
  } catch (err) {
    toast("Failed to load: " + err.message, "error");
  }
}

init();
