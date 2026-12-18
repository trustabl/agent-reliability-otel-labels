/**
 * @trustabl/agent-reliability-otel-labels: process-metadata labels for OpenTelemetry agent spans.
 *
 * This package never creates spans. It adds attributes to spans that some
 * other instrumentation library already created, so an agent must already be
 * instrumented for any of this to do anything.
 */

export * as keys from "./keys.js";
export type {
  AdmitVerdict,
  AgentHandoffMapper,
  AgentHandoffMedium,
  AgentHandoffTargetGuard,
  BindBudgetBand,
  BindCertStatus,
  BindingSource,
  BindingType,
  BudgetMeter,
  BudgetResponse,
  CatalogGrantType,
  CatalogLaunchResult,
  CompanyPolicyEnforcement,
  CompanyPolicyStage,
  ContainmentLevel,
  CotMode,
  CotVerifierResult,
  DataAction,
  DataRoutingTarget,
  DataSource,
  DriftPep,
  DspmResidualVerdict,
  EdgeType,
  EgressTlsDowngrade,
  EgressTlsVerify,
  ErrorClass,
  ExitReason,
  HookStatus,
  IdentityBindingKind,
  IdentityDebtCode,
  ObligationPath,
  ObligationProtection,
  ObligationStatus,
  ObligationTrigger,
  PayloadType,
  Pep,
  ProbePattern,
  ProofResult,
  ProverResult,
  RenderLinkScheme,
  RenderMode,
  RenderOrigin,
  RenderSurface,
  RendererPrivilege,
  RuleSource,
  SessionBand,
  SideEffect,
  StopPepReason,
  StopPepStatus,
  StopScope,
  TemplateEvalInputOrigin,
  TemplateEvalRenderer,
  TraceContextCarrier,
  TraceContextHop,
} from "./keys.js";

export { CanonicalizationError, canonicalFp, canonicalJson, stripVolatile } from "./canonical.js";

export {
  markProgress,
  markRetrievalSpan,
  markToolSpan,
  type RetrievalSpanOptions,
  type ToolSpanOptions,
} from "./spans.js";
export { markReasoning, type ReasoningOptions } from "./reasoning.js";
export { markRender, type Render } from "./render.js";
export { markTemplateEval, type TemplateEval } from "./template-eval.js";
export { type EgressTls, markEgressTls } from "./egress.js";
export { markTraceContext, type TraceContextSent } from "./trace-context.js";
export { type AgentHandoff, markAgentHandoff } from "./agent-handoff.js";
export { ERROR_TYPE_GUARDIAN_UNREACHABLE, markConstraint, markGuardianUnreachable } from "./constraint.js";

export { type Binding, bindAuthority } from "./authority.js";
export { Run, markExpectedTools, markHandoff, markRunEnd } from "./run.js";

export {
  markAdmission,
  markBoundEstate,
  markCollaboration,
  markEdge,
  markIdentity,
  markIntent,
  type AdmissionOptions,
  type BoundEstateOptions,
  type CollaborationOptions,
  type EdgeOptions,
  type IdentityOptions,
  type IntentOptions,
} from "./estate.js";

export {
  markAttestation,
  markCotEvidence,
  markDataPolicy,
  markDigitalTwin,
  markTemplateBinding,
  type AttestationOptions,
  type CotEvidenceOptions,
  type DataPolicyOptions,
  type DigitalTwinOptions,
  type TemplateBindingOptions,
} from "./evidence.js";

export {
  markBudget,
  markCatalogLaunch,
  markCompanyPolicy,
  markObligation,
  markSpend,
  type BudgetOptions,
  type CatalogLaunchOptions,
  type CompanyPolicyOptions,
  type ObligationOptions,
  type SpendOptions,
} from "./governance.js";

export { type ContainmentOptions, markContainment } from "./containment.js";
export { type ContractDriftOptions, markContractDrift } from "./drift.js";
export { type FleetWatchOptions, markFleetWatch } from "./fleet.js";
export { markSandboxAssurance, type SandboxAssuranceOptions } from "./sandbox.js";

export {
  markStopCommand,
  markStopPep,
  markStopResidual,
  markStopResumed,
  type StopCommandOptions,
  type StopPepOptions,
} from "./stop.js";
