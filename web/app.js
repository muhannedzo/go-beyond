"use strict";

// ---------------------------------------------------------------------------
// Small HTTP + DOM helpers
// ---------------------------------------------------------------------------

const $ = (sel) => document.querySelector(sel);

const skillState = {
  skills: [],
  byId: new Map(),
  nameIndex: new Map(),
  goals: [],
  profile: {},
  gap: {},
  path: {},
};

// Filename of the last dependency file picked for import (optional hint).
let depFilename = "";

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

// Map a 1..5 proficiency level onto the three named tiers used in the UI.
function levelLabel(level) {
  if (level <= 2) return "Beginner";
  if (level === 3) return "Intermediate";
  return "Advanced";
}
const levelClass = (level) => levelLabel(level).toLowerCase();
const snapLevel = (level) => (level <= 2 ? 1 : level === 3 ? 3 : 5);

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
  const skills = p.skills || [];
  const box = $("#profile-skills");
  if (!skills.length) {
    box.innerHTML = '<p class="hint">No skills yet. Add what you already know.</p>';
    return;
  }
  box.innerHTML = skills.map((sl) => {
    const snapped = snapLevel(sl.level);
    const years = sl.years || 0;
    const yrs = years + " yr" + (years === 1 ? "" : "s");
    const opt = (v, label) =>
      `<option value="${v}"${v === snapped ? " selected" : ""}>${label}</option>`;
    return `
      <div class="item mini">
        <span class="grow name">${escapeHtml(skillName(sl.skill_id))}</span>
        <span class="skill-badge ${levelClass(sl.level)}">${levelLabel(sl.level)} &middot; ${yrs}</span>
        <select data-level="${sl.skill_id}" title="Proficiency level">
          ${opt(1, "Beginner")}${opt(3, "Intermediate")}${opt(5, "Advanced")}
        </select>
        <input type="number" min="0" step="0.5" value="${years}" data-years="${sl.skill_id}" title="Years of experience">
        <button class="btn ghost small" data-skill-remove="${sl.skill_id}" title="Remove">&times;</button>
      </div>`;
  }).join("");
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
  $("#goal-targets").innerHTML = targets.length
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

function renderEstimate(path) {
  const el = $("#path-estimate");
  if (!path.total_steps) {
    el.textContent = "Estimated time to goal: —";
    return;
  }
  if (!path.estimated_hours) {
    el.textContent = "Goal reached — no work left";
    return;
  }
  el.textContent = `Estimated time to goal: ~${path.estimated_weeks} week(s) `
    + `(${path.estimated_hours}h at ${path.hours_per_week}h/week)`;
}

function renderPath() {
  const path = skillState.path;
  renderEstimate(path);

  const steps = path.steps || [];
  const nextBox = $("#path-next");
  if (!steps.length) {
    nextBox.innerHTML = "";
    $("#path-list").innerHTML = '<p class="hint">No path steps. Add a goal with target skills to generate a path.</p>';
    return;
  }

  const toggle = (id, checked) =>
    `<label class="step-toggle"><input type="checkbox" data-complete="${id}"${checked ? " checked" : ""}> Complete</label>`;

  nextBox.innerHTML = path.next_step
    ? `<div class="item">
         <span class="badge next">NEXT STEP</span>
         <span class="grow">
           <span class="name">${escapeHtml(path.next_step.name)}</span>
           <span class="meta" style="display:block">${escapeHtml(path.next_step.rationale)}</span>
         </span>
         ${toggle(path.next_step.skill_id, false)}
       </div>`
    : '<div class="item"><span class="badge done">DONE</span><span class="grow name">All steps complete. Goal reached!</span></div>';

  const badge = (st) => {
    if (st.status === "done") return "done";
    if (st.status === "next") return "next";
    return "pending";
  };

  $("#path-list").innerHTML = steps.map((st) => `
    <div class="item ${st.status === "done" ? "done" : ""}">
      <span class="badge ${badge(st)}">${badge(st)}</span>
      <span class="grow">
        <span class="name">${st.order}. ${escapeHtml(st.name)}</span>
        <span class="meta" style="display:block">${escapeHtml(st.rationale)}</span>
      </span>
      ${toggle(st.skill_id, st.status === "done")}
    </div>`).join("")
    + `<p class="hint">Progress: ${path.done_count}/${path.total_steps} steps complete.</p>`;
}

function renderAgent(result) {
  renderAgentChip(result.mode);
  $("#agent-reason").textContent = result.reason || "";
  const advice = result.advice || [];
  if (!result.summary && !advice.length) {
    $("#agent-output").innerHTML = '<p class="hint">No advice yet. Add a goal, then enrich.</p>';
    return;
  }
  $("#agent-output").innerHTML =
    (result.summary ? `<p class="summary" style="grid-column:1/-1">${escapeHtml(result.summary)}</p>` : "") +
    advice.map((a) => `
      <div class="advice">
        <h4>${escapeHtml(a.name)}</h4>
        <p>${escapeHtml(a.insight)}</p>
        ${a.mini_project ? `<div class="mp">Mini project: ${escapeHtml(a.mini_project)}</div>` : ""}
      </div>`).join("");
}

// --- stack-to-stack translator ---------------------------------------------

function renderTranslate(result) {
  const chip = $("#translate-mode");
  const isLLM = result.mode === "llm";
  chip.textContent = "agent: " + (isLLM ? "LLM" : "fallback");
  chip.className = "chip " + (isLLM ? "ok" : "warn");
  $("#translate-reason").textContent = result.reason || "";

  const concepts = result.concepts || [];
  const box = $("#translate-output");
  if (!result.summary && !concepts.length) {
    box.innerHTML = '<p class="hint">No translation yet. Add your current skills and a goal, then translate.</p>';
    return;
  }
  const head = `${escapeHtml(result.home_stack || "your stack")} `
    + `<span class="arrow">&rarr;</span> ${escapeHtml(result.target_stack || "target stack")}`;
  box.innerHTML =
    `<p class="summary" style="grid-column:1/-1">${head}</p>` +
    (result.summary ? `<p style="grid-column:1/-1">${escapeHtml(result.summary)}</p>` : "") +
    concepts.map((c) => `
      <div class="advice">
        <h4>${escapeHtml(c.home)} <span class="arrow">&rarr;</span> ${escapeHtml(c.target)}</h4>
        <p>${escapeHtml(c.explanation)}</p>
      </div>`).join("");
}

// --- readiness checkpoint (quiz) -------------------------------------------

const quizState = { skillId: null, answer: null };

async function openQuiz(skillId) {
  try {
    const q = await api("GET", "/api/quiz?skill_id=" + skillId);
    quizState.skillId = skillId;
    quizState.answer = null;
    $("#quiz-title").textContent = "Readiness checkpoint: " + q.skill_name;
    $("#quiz-prompt").textContent = q.prompt;
    const fb = $("#quiz-feedback");
    fb.hidden = true;
    fb.className = "quiz-feedback";
    $("#quiz-submit").disabled = true;
    $("#quiz-options").innerHTML = (q.options || []).map((opt, i) => `
      <label class="quiz-option">
        <input type="radio" name="quiz" value="${i}">
        <span>${escapeHtml(opt)}</span>
      </label>`).join("");
    $("#quiz-modal").hidden = false;
  } catch (err) {
    toast(err.message, "error");
    await refresh();
  }
}

function closeQuiz() {
  $("#quiz-modal").hidden = true;
  quizState.skillId = null;
  quizState.answer = null;
}

function markCorrectAnswer(index) {
  const labels = $("#quiz-options").querySelectorAll(".quiz-option");
  labels.forEach((el, i) => { if (i === index) el.classList.add("correct"); });
}

// --- adaptation banner ------------------------------------------------------

function pathSignature(path) {
  const ids = (path && path.steps ? path.steps : []).map((s) => s.skill_id).sort((a, b) => a - b);
  return ids.join(",") + "|" + ((path && path.goal_title) || "");
}

let bannerTimer = null;
function showBanner(html, kind) {
  const el = $("#adapt-banner");
  el.className = "banner" + (kind ? " " + kind : "");
  el.innerHTML = `<span>${html}</span><button class="close" title="Dismiss">&times;</button>`;
  el.hidden = false;
  el.querySelector(".close").addEventListener("click", () => { el.hidden = true; });
  clearTimeout(bannerTimer);
  bannerTimer = setTimeout(() => { el.hidden = true; }, 9000);
}

// Explain how the path changed after a profile/goal edit.
function announceAdaptation(prevPath, nextPath) {
  const prevIds = new Set((prevPath.steps || []).map((s) => s.skill_id));
  const nextIds = (nextPath.steps || []).map((s) => s.skill_id);
  const added = nextIds.filter((id) => !prevIds.has(id));
  const removed = [...prevIds].filter((id) => !nextIds.includes(id));

  let msg = "Learning path recalculated";
  if (added.length && !removed.length) msg += `: ${added.length} new step(s) added`;
  else if (removed.length && !added.length) msg += `: ${removed.length} step(s) removed`;
  else if (added.length && removed.length) msg += `: ${added.length} added, ${removed.length} removed`;
  else msg += ": contents updated";

  msg += `. Now ${nextPath.total_steps} step(s)`;
  if (nextPath.next_step) msg += `, next up: <strong>${escapeHtml(nextPath.next_step.name)}</strong>`;
  msg += ".";
  showBanner(msg);
}

function applyState(s, opts) {
  const initial = opts && opts.initial;
  const prevPath = skillState.path || {};
  const prevSig = pathSignature(prevPath);

  skillState.profile = s.profile || {};
  skillState.gap = s.gap || {};
  skillState.path = s.path || {};

  renderProfile();
  renderGoal();
  renderGap();
  renderPath();

  $("#skill-count").textContent = (skillState.profile.skills || []).length + " skills";

  // A changed step set (skills added/removed, or a new goal) signals adaptation.
  if (!initial && prevSig !== pathSignature(skillState.path)) {
    announceAdaptation(prevPath, skillState.path);
  }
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
  applyState(s, { initial: true });
}

// ---------------------------------------------------------------------------
// Wiring
// ---------------------------------------------------------------------------

function populateSkillOptions(skills) {
  $("#skill-options").innerHTML = skills
    .map((s) => `<option value="${escapeHtml(s.name)}"></option>`).join("");
}

function populateGoalTemplates(goals) {
  $("#goal-template").innerHTML = '<option value="">Custom goal…</option>' +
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
    const level = Number($("#known-level").value) || 3;
    const years = Number($("#known-years").value) || 0;
    input.value = "";
    saveProfile((p) => {
      p.skills = (p.skills || []).concat({ skill_id: id, level, years });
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
    const goal = skillState.goals[Number(e.target.value)];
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

  // Path progress toggles. Completing a step is gated behind a readiness
  // checkpoint; reopening one is immediate.
  const onToggle = (e) => {
    const cb = e.target.closest("input[data-complete]");
    if (!cb) return;
    const skillId = Number(cb.getAttribute("data-complete"));
    if (cb.checked) {
      cb.checked = false; // revert until the checkpoint is passed
      openQuiz(skillId);
      return;
    }
    post("/api/path/complete", { skill_id: skillId, done: false }, "Step reopened");
  };
  $("#path-list").addEventListener("change", onToggle);
  $("#path-next").addEventListener("change", onToggle);

  // Readiness checkpoint modal
  $("#quiz-options").addEventListener("change", (e) => {
    if (e.target.name !== "quiz") return;
    quizState.answer = Number(e.target.value);
    $("#quiz-submit").disabled = false;
  });
  $("#quiz-submit").addEventListener("click", async () => {
    if (quizState.answer == null) return;
    const btn = $("#quiz-submit");
    btn.disabled = true;
    try {
      const res = await api("POST", "/api/quiz/check",
        { skill_id: quizState.skillId, answer: quizState.answer });
      const fb = $("#quiz-feedback");
      fb.hidden = false;
      if (res.correct) {
        fb.className = "quiz-feedback ok";
        fb.textContent = "Correct! " + (res.explanation || "");
        const id = quizState.skillId;
        closeQuiz();
        toast("Checkpoint passed");
        post("/api/path/complete", { skill_id: id, done: true }, "Step completed");
      } else {
        fb.className = "quiz-feedback fail";
        fb.textContent = "Not quite. " + (res.explanation || "Review the topic and try again.");
        markCorrectAnswer(res.correct_index);
        btn.disabled = false;
      }
    } catch (err) {
      toast(err.message, "error");
      btn.disabled = false;
    }
  });
  $("#quiz-close").addEventListener("click", closeQuiz);
  $("#quiz-cancel").addEventListener("click", closeQuiz);
  $("#quiz-modal").addEventListener("click", (e) => {
    if (e.target === $("#quiz-modal")) closeQuiz();
  });

  // Dependency-file import
  $("#dep-file").addEventListener("change", async (e) => {
    const file = e.target.files && e.target.files[0];
    if (!file) return;
    depFilename = file.name;
    $("#dep-content").value = await file.text();
    toast("Loaded " + file.name);
  });
  $("#dep-import").addEventListener("click", async () => {
    const content = $("#dep-content").value;
    if (!content.trim()) return toast("Paste or upload a dependency file first", "error");
    const btn = $("#dep-import");
    btn.disabled = true;
    btn.textContent = "Detecting…";
    try {
      const s = await api("POST", "/api/profile/import", { content, filename: depFilename });
      applyState(s);
      const info = s.import || {};
      const added = info.added || [];
      const detected = info.detected || [];
      let msg = `Detected ${detected.length} skill(s) in ${info.source || "file"}`;
      msg += added.length
        ? `. Added ${added.length}: ${added.map((a) => a.name).join(", ")}`
        : ". All were already in your profile.";
      $("#dep-result").textContent = msg;
      toast(added.length ? `Imported ${added.length} skill(s)` : "No new skills to add");
    } catch (err) {
      $("#dep-result").textContent = "";
      toast(err.message, "error");
    } finally {
      btn.disabled = false;
      btn.textContent = "Detect skills";
    }
  });

  // Stack-to-stack translator
  $("#translate-btn").addEventListener("click", async () => {
    const btn = $("#translate-btn");
    btn.disabled = true;
    btn.textContent = "Translating…";
    try {
      const result = await api("POST", "/api/agent/translate",
        { simulate_failure: $("#translate-simulate").checked });
      renderTranslate(result);
      toast(result.mode === "llm" ? "Translated with the LLM" : "Using fallback translation");
    } catch (err) {
      toast(err.message, "error");
    } finally {
      btn.disabled = false;
      btn.textContent = "Translate my mental model";
    }
  });

  // Export
  $("#export-md").addEventListener("click", async () => {
    try {
      const res = await fetch("/api/path/markdown");
      if (!res.ok) throw new Error("export failed");
      const url = URL.createObjectURL(await res.blob());
      const a = document.createElement("a");
      a.href = url;
      a.download = "learning-path.md";
      document.body.appendChild(a);
      a.click();
      a.remove();
      URL.revokeObjectURL(url);
      toast("Learning path exported");
    } catch (err) {
      toast(err.message, "error");
    }
  });

  // Agent
  $("#enrich-btn").addEventListener("click", async () => {
    const btn = $("#enrich-btn");
    btn.disabled = true;
    btn.textContent = "Thinking…";
    try {
      const result = await api("POST", "/api/agent/enrich",
        { simulate_failure: $("#simulate-failure").checked });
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
