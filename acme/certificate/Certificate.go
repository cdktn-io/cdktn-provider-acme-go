// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package certificate

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-acme-go/acme/v17/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/cdktn-io/cdktn-provider-acme-go/acme/v17/certificate/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

// Represents a {@link https://registry.terraform.io/providers/vancluever/acme/3.8.1/docs/resources/certificate acme_certificate}.
type Certificate interface {
	cdktn.TerraformResource
	AccountKeyPem() *string
	SetAccountKeyPem(val *string)
	AccountKeyPemInput() *string
	// Experimental.
	CdktfStack() cdktn.TerraformStack
	CertificateDomain() *string
	CertificateNotAfter() *string
	CertificateNotBefore() *string
	CertificateP12() *string
	CertificateP12Password() *string
	SetCertificateP12Password(val *string)
	CertificateP12PasswordInput() *string
	CertificatePem() *string
	CertificateRequestPem() *string
	SetCertificateRequestPem(val *string)
	CertificateRequestPemInput() *string
	CertificateSerial() *string
	CertificateUrl() *string
	CertTimeout() *float64
	SetCertTimeout(val *float64)
	CertTimeoutInput() *float64
	CommonName() *string
	SetCommonName(val *string)
	CommonNameInput() *string
	// Experimental.
	Connection() interface{}
	// Experimental.
	SetConnection(val interface{})
	// Experimental.
	ConstructNodeMetadata() *map[string]interface{}
	// Experimental.
	Count() interface{}
	// Experimental.
	SetCount(val interface{})
	DeactivateAuthorizations() interface{}
	SetDeactivateAuthorizations(val interface{})
	DeactivateAuthorizationsInput() interface{}
	// Experimental.
	DependsOn() *[]*string
	// Experimental.
	SetDependsOn(val *[]*string)
	DisableAuthoritativePropagation() interface{}
	SetDisableAuthoritativePropagation(val interface{})
	DisableAuthoritativePropagationInput() interface{}
	DnsChallenge() CertificateDnsChallengeList
	DnsChallengeInput() interface{}
	// Experimental.
	ForEach() cdktn.ITerraformIterator
	// Experimental.
	SetForEach(val cdktn.ITerraformIterator)
	// Experimental.
	Fqn() *string
	// Experimental.
	FriendlyUniqueId() *string
	HttpChallenge() CertificateHttpChallengeOutputReference
	HttpChallengeInput() *CertificateHttpChallenge
	HttpMemcachedChallenge() CertificateHttpMemcachedChallengeOutputReference
	HttpMemcachedChallengeInput() *CertificateHttpMemcachedChallenge
	HttpS3Challenge() CertificateHttpS3ChallengeOutputReference
	HttpS3ChallengeInput() *CertificateHttpS3Challenge
	HttpWebrootChallenge() CertificateHttpWebrootChallengeOutputReference
	HttpWebrootChallengeInput() *CertificateHttpWebrootChallenge
	Id() *string
	SetId(val *string)
	IdInput() *string
	IssuerPem() *string
	KeyType() *string
	SetKeyType(val *string)
	KeyTypeInput() *string
	// Experimental.
	Lifecycle() *cdktn.TerraformResourceLifecycle
	// Experimental.
	SetLifecycle(val *cdktn.TerraformResourceLifecycle)
	MinDaysDynamic() interface{}
	SetMinDaysDynamic(val interface{})
	MinDaysDynamicInput() interface{}
	MinDaysRemaining() *float64
	SetMinDaysRemaining(val *float64)
	MinDaysRemainingInput() *float64
	MustStaple() interface{}
	SetMustStaple(val interface{})
	MustStapleInput() interface{}
	// The tree node.
	Node() constructs.Node
	PreCheckDelay() *float64
	SetPreCheckDelay(val *float64)
	PreCheckDelayInput() *float64
	PreferredChain() *string
	SetPreferredChain(val *string)
	PreferredChainInput() *string
	PrivateKeyPem() *string
	Profile() *string
	SetProfile(val *string)
	ProfileInput() *string
	PropagationWait() *float64
	SetPropagationWait(val *float64)
	PropagationWaitInput() *float64
	// Experimental.
	Provider() cdktn.TerraformProvider
	// Experimental.
	SetProvider(val cdktn.TerraformProvider)
	// Experimental.
	Provisioners() *[]interface{}
	// Experimental.
	SetProvisioners(val *[]interface{})
	// Experimental.
	RawOverrides() interface{}
	RecursiveNameservers() *[]*string
	SetRecursiveNameservers(val *[]*string)
	RecursiveNameserversInput() *[]*string
	RenewalInfoExplanationUrl() *string
	RenewalInfoIgnoreRetryAfter() interface{}
	SetRenewalInfoIgnoreRetryAfter(val interface{})
	RenewalInfoIgnoreRetryAfterInput() interface{}
	RenewalInfoMaxSleep() *float64
	SetRenewalInfoMaxSleep(val *float64)
	RenewalInfoMaxSleepInput() *float64
	RenewalInfoRetryAfter() *string
	RenewalInfoWindowEnd() *string
	RenewalInfoWindowSelected() *string
	RenewalInfoWindowStart() *string
	RevokeCertificateOnDestroy() interface{}
	SetRevokeCertificateOnDestroy(val interface{})
	RevokeCertificateOnDestroyInput() interface{}
	RevokeCertificateReason() *string
	SetRevokeCertificateReason(val *string)
	RevokeCertificateReasonInput() *string
	SubjectAlternativeNames() *[]*string
	SetSubjectAlternativeNames(val *[]*string)
	SubjectAlternativeNamesInput() *[]*string
	// Experimental.
	TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata
	// Experimental.
	TerraformMetaArguments() *map[string]interface{}
	// Experimental.
	TerraformResourceType() *string
	TlsChallenge() CertificateTlsChallengeOutputReference
	TlsChallengeInput() *CertificateTlsChallenge
	UseRenewalInfo() interface{}
	SetUseRenewalInfo(val interface{})
	UseRenewalInfoInput() interface{}
	ValidityDays() *float64
	SetValidityDays(val *float64)
	ValidityDaysInput() *float64
	// Adds a dependency on another element, rendered in `depends_on` after the existing entries of `dependsOn`.
	// Experimental.
	AddDependsOn(dependency cdktn.ITerraformDependable)
	// Adds a user defined moveTarget string to this resource to be later used in .moveTo(moveTarget) to resolve the location of the move.
	// Experimental.
	AddMoveTarget(moveTarget *string)
	// Experimental.
	AddOverride(path *string, value interface{})
	// Experimental.
	GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{}
	// Experimental.
	GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable
	// Experimental.
	GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool
	// Experimental.
	GetListAttribute(terraformAttribute *string) *[]*string
	// Experimental.
	GetNumberAttribute(terraformAttribute *string) *float64
	// Experimental.
	GetNumberListAttribute(terraformAttribute *string) *[]*float64
	// Experimental.
	GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64
	// Experimental.
	GetStringAttribute(terraformAttribute *string) *string
	// Experimental.
	GetStringMapAttribute(terraformAttribute *string) *map[string]*string
	// Experimental.
	HasResourceMove() interface{}
	// Experimental.
	ImportFrom(id *string, provider cdktn.TerraformProvider)
	// Address of one instance of this resource when it was created with `forEach` or `count`, usable wherever an `fqn` is, e.g. to reach an attribute of that instance with `Fn.lookupNested(res.instanceFqn("key"), ["attr"])`, which renders `type.id["key"].attr`. `Fn.lookupNested(res.fqn, ["key", "attr"])` would render `type.id.key.attr`, which Terraform rejects for `for_each`.
	// Experimental.
	InstanceFqn(key interface{}) *string
	// Experimental.
	InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable
	// Wraps a write-only attribute's already-mapped value so that `ProviderFeature.WRITE_ONLY_ATTRIBUTES` usage is registered at *resolve* time instead of at mutation time (setter/constructor). Called by generated bindings from `synthesizeAttributes()` and `synthesizeHclAttributes()`, e.g. `secret_key_wo: this.markWriteOnlyAttribute(cdktn.stringToTerraform(this._secretKeyWo))`; not intended to be called directly.
	//
	// `undefined` passes through completely unchanged, so the existing
	// undefined-filtering that omits unset attributes from synthesized
	// output (see `resolve()` in `tokens/private/resolve.ts`, and the
	// `value.value !== undefined` filter in generated
	// `synthesizeHclAttributes()`) keeps working untouched. `null` is also
	// passed through unchanged: it already renders as an explicit
	// null-out and must not arm the validation either.
	//
	// Any other value - including one that will itself resolve to nothing
	// (e.g. a `Lazy`/`IResolvable` producer with no value to contribute) -
	// is wrapped in a token whose `resolve()` defers to the real resolver
	// first and registers usage only if what comes back is not
	// `null`/`undefined`; the resolved value is then returned unchanged,
	// so what actually renders is untouched by this wrapper. A producer
	// that resolves to `undefined` therefore neither registers usage nor
	// leaves anything behind in the synthesized attribute - the omission
	// behaves exactly as if the attribute had never been set.
	//
	// Registration goes through `_registerResolveDiscoveredProviderFeatureUsage`
	// rather than `registerProviderFeatureUsage`: usage here is only known at
	// resolve time, and a given element can be resolved across many
	// synthesis passes over its lifetime (repeated `app.synth()` calls,
	// tests reusing a construct tree), so it must represent only the CURRENT
	// pass rather than accumulate forever. Every validation-enabled entry
	// point (`App.synth`; `Testing.synth`/`synthHcl` with validations;
	// `StackSynthesizer.synthesize`) runs a prepare step that deactivates any
	// stale registration and then resolves every element's `toTerraform()`
	// before that same entry point's validations run - see
	// `TerraformStack._runPreparingResolve` - so whatever this closure
	// (re-)registers during that prepare step is always visible to the
	// validation that reads it afterwards, and nothing left over from an
	// earlier pass leaks into the current one.
	// Experimental.
	MarkWriteOnlyAttribute(value interface{}) interface{}
	// Move the resource corresponding to "id" to this resource.
	//
	// Note that the resource being moved from must be marked as moved using its instance function.
	// Experimental.
	MoveFromId(id *string)
	// Moves this resource to the target resource given by moveTarget.
	// Experimental.
	MoveTo(moveTarget *string, index interface{})
	// Moves this resource to the resource corresponding to "id".
	// Experimental.
	MoveToId(id *string)
	// Overrides the auto-generated logical ID with a specific ID.
	// Experimental.
	OverrideLogicalId(newLogicalId *string)
	PutDnsChallenge(value interface{})
	PutHttpChallenge(value *CertificateHttpChallenge)
	PutHttpMemcachedChallenge(value *CertificateHttpMemcachedChallenge)
	PutHttpS3Challenge(value *CertificateHttpS3Challenge)
	PutHttpWebrootChallenge(value *CertificateHttpWebrootChallenge)
	PutTlsChallenge(value *CertificateTlsChallenge)
	// Registers a synth-time validation that the project's declared targetVersions admit the given provider-protocol feature family.
	//
	// Called by generated provider bindings when a versioned feature is
	// structurally in use - the element's existence in the construct tree
	// already implies the feature is used, e.g. constructing a
	// `TerraformEphemeralResource` at all - so, unlike
	// `_registerResolveDiscoveredProviderFeatureUsage`, this registration is
	// never deactivated by `_resetResolveDiscoveredProviderFeatureUsage`. Not
	// intended to be called directly by user code. Lives on `TerraformElement`
	// (rather than `TerraformResource`) so it covers any element subclass
	// that needs it.
	// Experimental.
	RegisterProviderFeatureUsage(feature cdktn.ProviderFeature)
	ResetCertificateP12Password()
	ResetCertificateRequestPem()
	ResetCertTimeout()
	ResetCommonName()
	ResetDeactivateAuthorizations()
	ResetDisableAuthoritativePropagation()
	ResetDnsChallenge()
	ResetHttpChallenge()
	ResetHttpMemcachedChallenge()
	ResetHttpS3Challenge()
	ResetHttpWebrootChallenge()
	ResetId()
	ResetKeyType()
	ResetMinDaysDynamic()
	ResetMinDaysRemaining()
	ResetMustStaple()
	// Resets a previously passed logical Id to use the auto-generated logical id again.
	// Experimental.
	ResetOverrideLogicalId()
	ResetPreCheckDelay()
	ResetPreferredChain()
	ResetProfile()
	ResetPropagationWait()
	ResetRecursiveNameservers()
	ResetRenewalInfoIgnoreRetryAfter()
	ResetRenewalInfoMaxSleep()
	ResetRevokeCertificateOnDestroy()
	ResetRevokeCertificateReason()
	ResetSubjectAlternativeNames()
	ResetTlsChallenge()
	ResetUseRenewalInfo()
	ResetValidityDays()
	SynthesizeAttributes() *map[string]interface{}
	SynthesizeHclAttributes() *map[string]interface{}
	// Experimental.
	ToHclTerraform() interface{}
	// Experimental.
	ToMetadata() interface{}
	// Returns a string representation of this construct.
	ToString() *string
	// Adds this resource to the terraform JSON output.
	// Experimental.
	ToTerraform() interface{}
	// Applies one or more mixins to this construct.
	//
	// Mixins are applied in order. The list of constructs is captured at the
	// start of the call, so constructs added by a mixin will not be visited.
	// Use multiple `with()` calls if subsequent mixins should apply to added
	// constructs.
	//
	// Returns: This construct for chaining.
	With(mixins ...constructs.IMixin) constructs.IConstruct
}

// The jsii proxy struct for Certificate
type jsiiProxy_Certificate struct {
	internal.Type__cdktnTerraformResource
}

func (j *jsiiProxy_Certificate) AccountKeyPem() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accountKeyPem",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) AccountKeyPemInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accountKeyPemInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) CdktfStack() cdktn.TerraformStack {
	var returns cdktn.TerraformStack
	_jsii_.Get(
		j,
		"cdktfStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) CertificateDomain() *string {
	var returns *string
	_jsii_.Get(
		j,
		"certificateDomain",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) CertificateNotAfter() *string {
	var returns *string
	_jsii_.Get(
		j,
		"certificateNotAfter",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) CertificateNotBefore() *string {
	var returns *string
	_jsii_.Get(
		j,
		"certificateNotBefore",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) CertificateP12() *string {
	var returns *string
	_jsii_.Get(
		j,
		"certificateP12",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) CertificateP12Password() *string {
	var returns *string
	_jsii_.Get(
		j,
		"certificateP12Password",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) CertificateP12PasswordInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"certificateP12PasswordInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) CertificatePem() *string {
	var returns *string
	_jsii_.Get(
		j,
		"certificatePem",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) CertificateRequestPem() *string {
	var returns *string
	_jsii_.Get(
		j,
		"certificateRequestPem",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) CertificateRequestPemInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"certificateRequestPemInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) CertificateSerial() *string {
	var returns *string
	_jsii_.Get(
		j,
		"certificateSerial",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) CertificateUrl() *string {
	var returns *string
	_jsii_.Get(
		j,
		"certificateUrl",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) CertTimeout() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"certTimeout",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) CertTimeoutInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"certTimeoutInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) CommonName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"commonName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) CommonNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"commonNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) Connection() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"connection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) ConstructNodeMetadata() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"constructNodeMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) Count() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"count",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) DeactivateAuthorizations() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"deactivateAuthorizations",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) DeactivateAuthorizationsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"deactivateAuthorizationsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) DependsOn() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"dependsOn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) DisableAuthoritativePropagation() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"disableAuthoritativePropagation",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) DisableAuthoritativePropagationInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"disableAuthoritativePropagationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) DnsChallenge() CertificateDnsChallengeList {
	var returns CertificateDnsChallengeList
	_jsii_.Get(
		j,
		"dnsChallenge",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) DnsChallengeInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"dnsChallengeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) ForEach() cdktn.ITerraformIterator {
	var returns cdktn.ITerraformIterator
	_jsii_.Get(
		j,
		"forEach",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) FriendlyUniqueId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"friendlyUniqueId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) HttpChallenge() CertificateHttpChallengeOutputReference {
	var returns CertificateHttpChallengeOutputReference
	_jsii_.Get(
		j,
		"httpChallenge",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) HttpChallengeInput() *CertificateHttpChallenge {
	var returns *CertificateHttpChallenge
	_jsii_.Get(
		j,
		"httpChallengeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) HttpMemcachedChallenge() CertificateHttpMemcachedChallengeOutputReference {
	var returns CertificateHttpMemcachedChallengeOutputReference
	_jsii_.Get(
		j,
		"httpMemcachedChallenge",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) HttpMemcachedChallengeInput() *CertificateHttpMemcachedChallenge {
	var returns *CertificateHttpMemcachedChallenge
	_jsii_.Get(
		j,
		"httpMemcachedChallengeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) HttpS3Challenge() CertificateHttpS3ChallengeOutputReference {
	var returns CertificateHttpS3ChallengeOutputReference
	_jsii_.Get(
		j,
		"httpS3Challenge",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) HttpS3ChallengeInput() *CertificateHttpS3Challenge {
	var returns *CertificateHttpS3Challenge
	_jsii_.Get(
		j,
		"httpS3ChallengeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) HttpWebrootChallenge() CertificateHttpWebrootChallengeOutputReference {
	var returns CertificateHttpWebrootChallengeOutputReference
	_jsii_.Get(
		j,
		"httpWebrootChallenge",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) HttpWebrootChallengeInput() *CertificateHttpWebrootChallenge {
	var returns *CertificateHttpWebrootChallenge
	_jsii_.Get(
		j,
		"httpWebrootChallengeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) Id() *string {
	var returns *string
	_jsii_.Get(
		j,
		"id",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) IdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"idInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) IssuerPem() *string {
	var returns *string
	_jsii_.Get(
		j,
		"issuerPem",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) KeyType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"keyType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) KeyTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"keyTypeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) Lifecycle() *cdktn.TerraformResourceLifecycle {
	var returns *cdktn.TerraformResourceLifecycle
	_jsii_.Get(
		j,
		"lifecycle",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) MinDaysDynamic() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"minDaysDynamic",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) MinDaysDynamicInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"minDaysDynamicInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) MinDaysRemaining() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"minDaysRemaining",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) MinDaysRemainingInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"minDaysRemainingInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) MustStaple() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"mustStaple",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) MustStapleInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"mustStapleInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) PreCheckDelay() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"preCheckDelay",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) PreCheckDelayInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"preCheckDelayInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) PreferredChain() *string {
	var returns *string
	_jsii_.Get(
		j,
		"preferredChain",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) PreferredChainInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"preferredChainInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) PrivateKeyPem() *string {
	var returns *string
	_jsii_.Get(
		j,
		"privateKeyPem",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) Profile() *string {
	var returns *string
	_jsii_.Get(
		j,
		"profile",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) ProfileInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"profileInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) PropagationWait() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"propagationWait",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) PropagationWaitInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"propagationWaitInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) Provider() cdktn.TerraformProvider {
	var returns cdktn.TerraformProvider
	_jsii_.Get(
		j,
		"provider",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) Provisioners() *[]interface{} {
	var returns *[]interface{}
	_jsii_.Get(
		j,
		"provisioners",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) RawOverrides() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rawOverrides",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) RecursiveNameservers() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"recursiveNameservers",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) RecursiveNameserversInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"recursiveNameserversInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) RenewalInfoExplanationUrl() *string {
	var returns *string
	_jsii_.Get(
		j,
		"renewalInfoExplanationUrl",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) RenewalInfoIgnoreRetryAfter() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"renewalInfoIgnoreRetryAfter",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) RenewalInfoIgnoreRetryAfterInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"renewalInfoIgnoreRetryAfterInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) RenewalInfoMaxSleep() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"renewalInfoMaxSleep",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) RenewalInfoMaxSleepInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"renewalInfoMaxSleepInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) RenewalInfoRetryAfter() *string {
	var returns *string
	_jsii_.Get(
		j,
		"renewalInfoRetryAfter",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) RenewalInfoWindowEnd() *string {
	var returns *string
	_jsii_.Get(
		j,
		"renewalInfoWindowEnd",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) RenewalInfoWindowSelected() *string {
	var returns *string
	_jsii_.Get(
		j,
		"renewalInfoWindowSelected",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) RenewalInfoWindowStart() *string {
	var returns *string
	_jsii_.Get(
		j,
		"renewalInfoWindowStart",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) RevokeCertificateOnDestroy() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"revokeCertificateOnDestroy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) RevokeCertificateOnDestroyInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"revokeCertificateOnDestroyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) RevokeCertificateReason() *string {
	var returns *string
	_jsii_.Get(
		j,
		"revokeCertificateReason",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) RevokeCertificateReasonInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"revokeCertificateReasonInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) SubjectAlternativeNames() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"subjectAlternativeNames",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) SubjectAlternativeNamesInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"subjectAlternativeNamesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata {
	var returns *cdktn.TerraformProviderGeneratorMetadata
	_jsii_.Get(
		j,
		"terraformGeneratorMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) TerraformMetaArguments() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"terraformMetaArguments",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) TerraformResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) TlsChallenge() CertificateTlsChallengeOutputReference {
	var returns CertificateTlsChallengeOutputReference
	_jsii_.Get(
		j,
		"tlsChallenge",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) TlsChallengeInput() *CertificateTlsChallenge {
	var returns *CertificateTlsChallenge
	_jsii_.Get(
		j,
		"tlsChallengeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) UseRenewalInfo() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"useRenewalInfo",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) UseRenewalInfoInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"useRenewalInfoInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) ValidityDays() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"validityDays",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Certificate) ValidityDaysInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"validityDaysInput",
		&returns,
	)
	return returns
}


// Create a new {@link https://registry.terraform.io/providers/vancluever/acme/3.8.1/docs/resources/certificate acme_certificate} Resource.
func NewCertificate(scope constructs.Construct, id *string, config *CertificateConfig) Certificate {
	_init_.Initialize()

	if err := validateNewCertificateParameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_Certificate{}

	_jsii_.Create(
		"@cdktn/provider-acme.certificate.Certificate",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Create a new {@link https://registry.terraform.io/providers/vancluever/acme/3.8.1/docs/resources/certificate acme_certificate} Resource.
func NewCertificate_Override(c Certificate, scope constructs.Construct, id *string, config *CertificateConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-acme.certificate.Certificate",
		[]interface{}{scope, id, config},
		c,
	)
}

func (j *jsiiProxy_Certificate)SetAccountKeyPem(val *string) {
	if err := j.validateSetAccountKeyPemParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"accountKeyPem",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetCertificateP12Password(val *string) {
	if err := j.validateSetCertificateP12PasswordParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"certificateP12Password",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetCertificateRequestPem(val *string) {
	if err := j.validateSetCertificateRequestPemParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"certificateRequestPem",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetCertTimeout(val *float64) {
	if err := j.validateSetCertTimeoutParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"certTimeout",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetCommonName(val *string) {
	if err := j.validateSetCommonNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"commonName",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetConnection(val interface{}) {
	if err := j.validateSetConnectionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"connection",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetCount(val interface{}) {
	if err := j.validateSetCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"count",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetDeactivateAuthorizations(val interface{}) {
	if err := j.validateSetDeactivateAuthorizationsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"deactivateAuthorizations",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetDependsOn(val *[]*string) {
	_jsii_.Set(
		j,
		"dependsOn",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetDisableAuthoritativePropagation(val interface{}) {
	if err := j.validateSetDisableAuthoritativePropagationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"disableAuthoritativePropagation",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetForEach(val cdktn.ITerraformIterator) {
	_jsii_.Set(
		j,
		"forEach",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetId(val *string) {
	if err := j.validateSetIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"id",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetKeyType(val *string) {
	if err := j.validateSetKeyTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"keyType",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetLifecycle(val *cdktn.TerraformResourceLifecycle) {
	if err := j.validateSetLifecycleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"lifecycle",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetMinDaysDynamic(val interface{}) {
	if err := j.validateSetMinDaysDynamicParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"minDaysDynamic",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetMinDaysRemaining(val *float64) {
	if err := j.validateSetMinDaysRemainingParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"minDaysRemaining",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetMustStaple(val interface{}) {
	if err := j.validateSetMustStapleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"mustStaple",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetPreCheckDelay(val *float64) {
	if err := j.validateSetPreCheckDelayParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"preCheckDelay",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetPreferredChain(val *string) {
	if err := j.validateSetPreferredChainParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"preferredChain",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetProfile(val *string) {
	if err := j.validateSetProfileParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"profile",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetPropagationWait(val *float64) {
	if err := j.validateSetPropagationWaitParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"propagationWait",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetProvider(val cdktn.TerraformProvider) {
	_jsii_.Set(
		j,
		"provider",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetProvisioners(val *[]interface{}) {
	if err := j.validateSetProvisionersParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"provisioners",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetRecursiveNameservers(val *[]*string) {
	if err := j.validateSetRecursiveNameserversParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"recursiveNameservers",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetRenewalInfoIgnoreRetryAfter(val interface{}) {
	if err := j.validateSetRenewalInfoIgnoreRetryAfterParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"renewalInfoIgnoreRetryAfter",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetRenewalInfoMaxSleep(val *float64) {
	if err := j.validateSetRenewalInfoMaxSleepParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"renewalInfoMaxSleep",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetRevokeCertificateOnDestroy(val interface{}) {
	if err := j.validateSetRevokeCertificateOnDestroyParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"revokeCertificateOnDestroy",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetRevokeCertificateReason(val *string) {
	if err := j.validateSetRevokeCertificateReasonParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"revokeCertificateReason",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetSubjectAlternativeNames(val *[]*string) {
	if err := j.validateSetSubjectAlternativeNamesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"subjectAlternativeNames",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetUseRenewalInfo(val interface{}) {
	if err := j.validateSetUseRenewalInfoParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"useRenewalInfo",
		val,
	)
}

func (j *jsiiProxy_Certificate)SetValidityDays(val *float64) {
	if err := j.validateSetValidityDaysParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"validityDays",
		val,
	)
}

// Generates CDKTN code for importing a Certificate resource upon running "cdktn plan <stack-name>".
func Certificate_GenerateConfigForImport(scope constructs.Construct, importToId *string, importFromId *string, provider cdktn.TerraformProvider) cdktn.ImportableResource {
	_init_.Initialize()

	if err := validateCertificate_GenerateConfigForImportParameters(scope, importToId, importFromId); err != nil {
		panic(err)
	}
	var returns cdktn.ImportableResource

	_jsii_.StaticInvoke(
		"@cdktn/provider-acme.certificate.Certificate",
		"generateConfigForImport",
		[]interface{}{scope, importToId, importFromId, provider},
		&returns,
	)

	return returns
}

// Checks if `x` is a construct.
//
// Use this method instead of `instanceof` to properly detect `Construct`
// instances, even when the construct library is symlinked.
//
// Explanation: in JavaScript, multiple copies of the `constructs` library on
// disk are seen as independent, completely different libraries. As a
// consequence, the class `Construct` in each copy of the `constructs` library
// is seen as a different class, and an instance of one class will not test as
// `instanceof` the other class. `npm install` will not create installations
// like this, but users may manually symlink construct libraries together or
// use a monorepo tool: in those cases, multiple copies of the `constructs`
// library can be accidentally installed, and `instanceof` will behave
// unpredictably. It is safest to avoid using `instanceof`, and using
// this type-testing method instead.
//
// Returns: true if `x` is an object created from a class which extends `Construct`.
func Certificate_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCertificate_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-acme.certificate.Certificate",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func Certificate_IsTerraformElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCertificate_IsTerraformElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-acme.certificate.Certificate",
		"isTerraformElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func Certificate_IsTerraformResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCertificate_IsTerraformResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-acme.certificate.Certificate",
		"isTerraformResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func Certificate_TfResourceType() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"@cdktn/provider-acme.certificate.Certificate",
		"tfResourceType",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_Certificate) AddDependsOn(dependency cdktn.ITerraformDependable) {
	if err := c.validateAddDependsOnParameters(dependency); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependsOn",
		[]interface{}{dependency},
	)
}

func (c *jsiiProxy_Certificate) AddMoveTarget(moveTarget *string) {
	if err := c.validateAddMoveTargetParameters(moveTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addMoveTarget",
		[]interface{}{moveTarget},
	)
}

func (c *jsiiProxy_Certificate) AddOverride(path *string, value interface{}) {
	if err := c.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (c *jsiiProxy_Certificate) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := c.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		c,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_Certificate) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := c.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		c,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_Certificate) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := c.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		c,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_Certificate) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := c.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		c,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_Certificate) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := c.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		c,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_Certificate) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := c.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		c,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_Certificate) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := c.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		c,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_Certificate) GetStringAttribute(terraformAttribute *string) *string {
	if err := c.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		c,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_Certificate) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := c.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		c,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_Certificate) HasResourceMove() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		c,
		"hasResourceMove",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_Certificate) ImportFrom(id *string, provider cdktn.TerraformProvider) {
	if err := c.validateImportFromParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"importFrom",
		[]interface{}{id, provider},
	)
}

func (c *jsiiProxy_Certificate) InstanceFqn(key interface{}) *string {
	if err := c.validateInstanceFqnParameters(key); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		c,
		"instanceFqn",
		[]interface{}{key},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_Certificate) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := c.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		c,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_Certificate) MarkWriteOnlyAttribute(value interface{}) interface{} {
	if err := c.validateMarkWriteOnlyAttributeParameters(value); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		c,
		"markWriteOnlyAttribute",
		[]interface{}{value},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_Certificate) MoveFromId(id *string) {
	if err := c.validateMoveFromIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"moveFromId",
		[]interface{}{id},
	)
}

func (c *jsiiProxy_Certificate) MoveTo(moveTarget *string, index interface{}) {
	if err := c.validateMoveToParameters(moveTarget, index); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"moveTo",
		[]interface{}{moveTarget, index},
	)
}

func (c *jsiiProxy_Certificate) MoveToId(id *string) {
	if err := c.validateMoveToIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"moveToId",
		[]interface{}{id},
	)
}

func (c *jsiiProxy_Certificate) OverrideLogicalId(newLogicalId *string) {
	if err := c.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (c *jsiiProxy_Certificate) PutDnsChallenge(value interface{}) {
	if err := c.validatePutDnsChallengeParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"putDnsChallenge",
		[]interface{}{value},
	)
}

func (c *jsiiProxy_Certificate) PutHttpChallenge(value *CertificateHttpChallenge) {
	if err := c.validatePutHttpChallengeParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"putHttpChallenge",
		[]interface{}{value},
	)
}

func (c *jsiiProxy_Certificate) PutHttpMemcachedChallenge(value *CertificateHttpMemcachedChallenge) {
	if err := c.validatePutHttpMemcachedChallengeParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"putHttpMemcachedChallenge",
		[]interface{}{value},
	)
}

func (c *jsiiProxy_Certificate) PutHttpS3Challenge(value *CertificateHttpS3Challenge) {
	if err := c.validatePutHttpS3ChallengeParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"putHttpS3Challenge",
		[]interface{}{value},
	)
}

func (c *jsiiProxy_Certificate) PutHttpWebrootChallenge(value *CertificateHttpWebrootChallenge) {
	if err := c.validatePutHttpWebrootChallengeParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"putHttpWebrootChallenge",
		[]interface{}{value},
	)
}

func (c *jsiiProxy_Certificate) PutTlsChallenge(value *CertificateTlsChallenge) {
	if err := c.validatePutTlsChallengeParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"putTlsChallenge",
		[]interface{}{value},
	)
}

func (c *jsiiProxy_Certificate) RegisterProviderFeatureUsage(feature cdktn.ProviderFeature) {
	if err := c.validateRegisterProviderFeatureUsageParameters(feature); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"registerProviderFeatureUsage",
		[]interface{}{feature},
	)
}

func (c *jsiiProxy_Certificate) ResetCertificateP12Password() {
	_jsii_.InvokeVoid(
		c,
		"resetCertificateP12Password",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetCertificateRequestPem() {
	_jsii_.InvokeVoid(
		c,
		"resetCertificateRequestPem",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetCertTimeout() {
	_jsii_.InvokeVoid(
		c,
		"resetCertTimeout",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetCommonName() {
	_jsii_.InvokeVoid(
		c,
		"resetCommonName",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetDeactivateAuthorizations() {
	_jsii_.InvokeVoid(
		c,
		"resetDeactivateAuthorizations",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetDisableAuthoritativePropagation() {
	_jsii_.InvokeVoid(
		c,
		"resetDisableAuthoritativePropagation",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetDnsChallenge() {
	_jsii_.InvokeVoid(
		c,
		"resetDnsChallenge",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetHttpChallenge() {
	_jsii_.InvokeVoid(
		c,
		"resetHttpChallenge",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetHttpMemcachedChallenge() {
	_jsii_.InvokeVoid(
		c,
		"resetHttpMemcachedChallenge",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetHttpS3Challenge() {
	_jsii_.InvokeVoid(
		c,
		"resetHttpS3Challenge",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetHttpWebrootChallenge() {
	_jsii_.InvokeVoid(
		c,
		"resetHttpWebrootChallenge",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetId() {
	_jsii_.InvokeVoid(
		c,
		"resetId",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetKeyType() {
	_jsii_.InvokeVoid(
		c,
		"resetKeyType",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetMinDaysDynamic() {
	_jsii_.InvokeVoid(
		c,
		"resetMinDaysDynamic",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetMinDaysRemaining() {
	_jsii_.InvokeVoid(
		c,
		"resetMinDaysRemaining",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetMustStaple() {
	_jsii_.InvokeVoid(
		c,
		"resetMustStaple",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetOverrideLogicalId() {
	_jsii_.InvokeVoid(
		c,
		"resetOverrideLogicalId",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetPreCheckDelay() {
	_jsii_.InvokeVoid(
		c,
		"resetPreCheckDelay",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetPreferredChain() {
	_jsii_.InvokeVoid(
		c,
		"resetPreferredChain",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetProfile() {
	_jsii_.InvokeVoid(
		c,
		"resetProfile",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetPropagationWait() {
	_jsii_.InvokeVoid(
		c,
		"resetPropagationWait",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetRecursiveNameservers() {
	_jsii_.InvokeVoid(
		c,
		"resetRecursiveNameservers",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetRenewalInfoIgnoreRetryAfter() {
	_jsii_.InvokeVoid(
		c,
		"resetRenewalInfoIgnoreRetryAfter",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetRenewalInfoMaxSleep() {
	_jsii_.InvokeVoid(
		c,
		"resetRenewalInfoMaxSleep",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetRevokeCertificateOnDestroy() {
	_jsii_.InvokeVoid(
		c,
		"resetRevokeCertificateOnDestroy",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetRevokeCertificateReason() {
	_jsii_.InvokeVoid(
		c,
		"resetRevokeCertificateReason",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetSubjectAlternativeNames() {
	_jsii_.InvokeVoid(
		c,
		"resetSubjectAlternativeNames",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetTlsChallenge() {
	_jsii_.InvokeVoid(
		c,
		"resetTlsChallenge",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetUseRenewalInfo() {
	_jsii_.InvokeVoid(
		c,
		"resetUseRenewalInfo",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) ResetValidityDays() {
	_jsii_.InvokeVoid(
		c,
		"resetValidityDays",
		nil, // no parameters
	)
}

func (c *jsiiProxy_Certificate) SynthesizeAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		c,
		"synthesizeAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_Certificate) SynthesizeHclAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		c,
		"synthesizeHclAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_Certificate) ToHclTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		c,
		"toHclTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_Certificate) ToMetadata() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		c,
		"toMetadata",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_Certificate) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		c,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_Certificate) ToTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		c,
		"toTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_Certificate) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		c,
		"with",
		args,
		&returns,
	)

	return returns
}

