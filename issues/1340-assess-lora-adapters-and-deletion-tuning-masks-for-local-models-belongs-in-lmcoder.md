# 1340 — Assess LoRA adapters and Deletion Tuning masks for local models (belongs in lmcoder)

**Status**: Open — fit assessed: no harnez code change; work belongs in lmcoder
**Priority**: P3 (Low)
**Severity**: Minor
**Category**: Architecture
**Related**: [[1339-adopt-skillopt-to-train-harnez-skills-against-eval-sets-with-a-held-out-gate]] (the text-space alternative), [[633-harnez-decide-decision-model-abstraction-backend-engine-jev-lmcoder-needle3-laya]], [[216-switch-telemetry-classifier-from-claude-cli-to-lmcoder-local-slm]], [[225-local-slm-batch-classifier-reliability-and-accuracy]], lmcoder repo (`/home/alfred/projects/lmcoder`, `docs/models/Ranking.md`, `docs/LocalInferenceStack.md`)

---

## 1. Problem & Motivation

The owner asked "if we can adopt some LoRAs or deletion masks", via a Better Stack short
(https://youtube.com/shorts/sCRutOveO50, "They Deleted Part of an AI's Brain… and It Got
Smarter?!").

Both techniques change model weights, and harnez never touches model weights. harnez
reaches local models only through an OpenAI-compatible endpoint served by lmcoder
(`DefaultLocalClassifier`, 216; the decide backends, 633). This ticket records the fit
verdict and hands the real work to lmcoder.

## 2. Technical Specification / Findings

What the video covers (primary sources, read 2026-12-01):

- Paper: "The Surprising Effectiveness of Deleting Weights in LLM Post-Training" (Lu, Yang,
  Lasby, Pote, Ioannou, Ren; NYU and University of Calgary), https://arxiv.org/abs/2611.10866.
  The repo README says NeurIPS 2026. Code: https://github.com/agentic-learning-ai-lab/deleting-weights
  (MIT). Project page: https://agenticlearning.ai/deleting-weights/. Released masks:
  https://huggingface.co/Jacklu0831/deletion-tuning-masks.
- Method ("Deletion Tuning"): learn a binary mask over the transformer gate projections.
  Zeroing fewer than 0.05% of weights is reported to match full fine-tuning under RL
  (GRPO), SFT and on-policy distillation. Two further claims: the mask is hundreds to
  thousands of times smaller than a full checkpoint, and it forgets less than FFT, LoRA or
  random sparse tuning. Prior-task accuracy stays near base, while the others lose up to
  5.4 points. All numbers are the paper's own and were not reproduced here.
- Deployment: `src/apply_mask.py` zeroes the masked weights and saves a standard
  Transformers or vLLM model. The mask is not a runtime adapter. Each mask produces its own
  full-size model.
- Training needs CUDA stacks. The README pins torch cu126 wheels, flash-attn, vLLM 0.11 and
  verl. The paper's models are Llama 3.x (1B to 8B) and Qwen2.5 (0.5B to 14B), plus
  Qwen3-30B-A3B.
- The released masks target research benchmarks: GSM8K/SimpleRL-Zoo math, MMLU-Pro and
  BBEH categories, and ToolAlpaca/Science. None targets a coding-agent or harnez task.

LoRA, for comparison: the installed `llama-server` (llama.cpp) has `--lora`,
`--lora-scaled`, and `--lora-init-without-apply` with hot-swap through
`POST /lora-adapters`, checked with `llama-server --help` on this host. So one base model
can serve several small adapters. lmcoder's `docs/models/Ranking.md` already lists a LoRA
model: Bespoke Nimble 9B is a ~165 MiB adapter on Qwen3.5-9B.

Fit verdict:

- **harnez: no code change.** harnez neither trains nor serves models. A tuned model would
  reach harnez as just another model name behind the same endpoint, configured in `spec/`
  like any other model.
- **lmcoder: possible fit.** Serving LoRA adapters through `llama-server --lora`, or
  serving a masked model after converting it to GGUF, is lmcoder's domain: model profiles,
  memory budgets, devices.
- **Training either one** needs a GPU and a task dataset. The only realistic harnez-shaped
  target is a narrow local decision model: typed decisions (633) or note classification
  (216/225), using our own labelled data. Coding-agent quality is out of reach at these
  model sizes.
- **Deletion masks vs LoRA for us:** LoRA is easier to deploy. Its adapters hot-swap on
  one base model, while each mask needs a full model copy. Masks may forget less, which
  matters if one model must keep its general skills.

Open questions (all unverified):

- Does a masked model survive GGUF conversion and quantization (Q4/Q5) with its gain
  intact? The 0.05% zeroed weights may interact with block quantization.
- Can the deletion-weights training scripts run on the x600's RTX 3060 (12 GB, per lmcoder
  `docs/X600ServerOnboarding.md`) for a 1B to 3B model? The README targets larger CUDA
  setups. AMD/ROCm hosts would need porting.
- Do we have, or want to build, a labelled dataset for any harnez decision task? Without
  one there is nothing to train.
- Does the owner want training on local hardware at all, or only serving of published
  adapters?

## 3. Implementation & Verification Plan

Goal: decide whether lmcoder should support LoRA adapters and/or Deletion Tuning masks.
harnez only consumes the result.

1. File a ticket in lmcoder once the owner agrees. It was not filed with this ticket because
   the owner asked only for harnez tickets. Proposed scope:
   - Serving canary: load one published GGUF LoRA through `llama-server --lora` behind
     `lmcoder serve`, and confirm hot-swap through `POST /lora-adapters`.
   - Mask canary: run `src/apply_mask.py` on the released
     `sft/llama-3.2-1b-instruct-mmlu-pro` mask, then convert to GGUF, quantize, and compare
     one MMLU-Pro category against the unmasked base on lmcoder. This answers the
     quantization question cheaply, with no training.
2. Revisit harnez only if a tuned local model clearly beats the current local classifier
   or decide model. The change would then be a `spec/` model entry, not new code.

Acceptance for this ticket: the owner confirms the verdict and the lmcoder ticket is filed
(or the idea is dropped). Then close it with `--no-code`.
