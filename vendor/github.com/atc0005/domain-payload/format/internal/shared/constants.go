// Copyright 2026 Adam Chalkley
//
// https://github.com/atc0005/domain-payload
//
// Licensed under the MIT License. See LICENSE file in the project root for
// full license information.

package shared

// RDAP serves multiple kinds of registry data.
//
// RFC 9082, the current RDAP Query Format specification, explicitly describes
// RDAP as retrieving registration information from both Regional Internet
// Registries (RIRs) and Domain Name Registries (DNRs).
//
// DNR: Domain Name Registry
//
// - example.com
// - example.org
// - other registered domain names
//
// RIR: Regional Internet Registry
//
// - IPv4 networks
// - IPv6 networks
// - Autonomous System Numbers (ASNs)

// Confirmed Registration Data Access Protocol (RDAP) status values.
//
// See also https://datatracker.ietf.org/doc/html/rfc8056#section-2
const (
	StatusTextRDAPActive                   string = "active"
	StatusTextRDAPAddPeriod                string = "add period"
	StatusTextRDAPAssociated               string = "associated"
	StatusTextRDAPAutoRenewPeriod          string = "auto renew period"
	StatusTextRDAPClientDeleteProhibited   string = "client delete prohibited"
	StatusTextRDAPClientHold               string = "client hold"
	StatusTextRDAPClientRenewProhibited    string = "client renew prohibited"
	StatusTextRDAPClientTransferProhibited string = "client transfer prohibited"
	StatusTextRDAPClientUpdateProhibited   string = "client update prohibited"
	StatusTextRDAPDeleteProhibited         string = "delete prohibited" // Normally applies to DNR domain names.
	StatusTextRDAPInactive                 string = "inactive"
	StatusTextRDAPLocked                   string = "locked"
	StatusTextRDAPObscured                 string = "obscured"
	StatusTextRDAPPendingCreate            string = "pending create"
	StatusTextRDAPPendingDelete            string = "pending delete"
	StatusTextRDAPPendingRenew             string = "pending renew"
	StatusTextRDAPPendingRestore           string = "pending restore"
	StatusTextRDAPPendingTransfer          string = "pending transfer"
	StatusTextRDAPPendingUpdate            string = "pending update"
	StatusTextRDAPPrivate                  string = "private"
	StatusTextRDAPProxy                    string = "proxy"
	StatusTextRDAPRedemptionPeriod         string = "redemption period"
	StatusTextRDAPRemoved                  string = "removed"
	StatusTextRDAPRenewPeriod              string = "renew period"
	StatusTextRDAPRenewProhibited          string = "renew prohibited"
	StatusTextRDAPServerDeleteProhibited   string = "server delete prohibited"
	StatusTextRDAPServerHold               string = "server hold"
	StatusTextRDAPServerRenewProhibited    string = "server renew prohibited"
	StatusTextRDAPServerTransferProhibited string = "server transfer prohibited"
	StatusTextRDAPServerUpdateProhibited   string = "server update prohibited"
	StatusTextRDAPTransferPeriod           string = "transfer period"
	StatusTextRDAPTransferProhibited       string = "transfer prohibited" // Normally applies to DNR domain names.
	StatusTextRDAPUpdateProhibited         string = "update prohibited"
	StatusTextRDAPValidated                string = "validated"
)

// Confirmed WHOIS Extensible Provisioning Protocol (EPP) status values.
//
// See also:
//
//   - https://datatracker.ietf.org/doc/html/rfc8056#section-2
//   - https://seo.domains/seo-resources/registrars-registries/epp-protocol/
//   - EPP Domain Name Mapping RFC 5731
//   - EPP RFC 3915
//   - EPP Host Mapping RFC 5732
//   - EPP Contact Mapping RFC 5733
const (
	StatusTextWHOISActive                   string = "ok"
	StatusTextWHOISAddPeriod                string = "addPeriod"
	StatusTextWHOISAssociated               string = "linked"
	StatusTextWHOISAutoRenewPeriod          string = "autoRenewPeriod"
	StatusTextWHOISClientDeleteProhibited   string = "clientDeleteProhibited"
	StatusTextWHOISClientHold               string = "clientHold"
	StatusTextWHOISClientRenewProhibited    string = "clientRenewProhibited"
	StatusTextWHOISClientTransferProhibited string = "clientTransferProhibited"
	StatusTextWHOISClientUpdateProhibited   string = "clientUpdateProhibited"
	StatusTextWHOISInactive                 string = "inactive"
	StatusTextWHOISPendingCreate            string = "pendingCreate"
	StatusTextWHOISPendingDelete            string = "pendingDelete"
	StatusTextWHOISPendingRenew             string = "pendingRenew"
	StatusTextWHOISPendingRestore           string = "pendingRestore"
	StatusTextWHOISPendingTransfer          string = "pendingTransfer"
	StatusTextWHOISPendingUpdate            string = "pendingUpdate"
	StatusTextWHOISRedemptionPeriod         string = "redemptionPeriod"
	StatusTextWHOISRenewPeriod              string = "renewPeriod"
	StatusTextWHOISServerDeleteProhibited   string = "serverDeleteProhibited"
	StatusTextWHOISServerHold               string = "serverHold"
	StatusTextWHOISServerRenewProhibited    string = "serverRenewProhibited"
	StatusTextWHOISServerTransferProhibited string = "serverTransferProhibited"
	StatusTextWHOISServerUpdateProhibited   string = "serverUpdateProhibited"
	StatusTextWHOISTransferPeriod           string = "transferPeriod"
)

// StatusTextPotentiallyUnsupported is used to indicate that there may not be
// an equivalent WHOIS status value for a given RDAP status value.
const StatusTextPotentiallyUnsupported string = "PotentiallyUnsupported"

// Potentially unsupported WHOIS analogues for RDAP status values.
//
// FIXME: Is there an equivalent EPP value?
const (
	StatusTextWHOISDeleteProhibited   string = StatusTextPotentiallyUnsupported
	StatusTextWHOISLocked             string = StatusTextPotentiallyUnsupported
	StatusTextWHOISObscured           string = StatusTextPotentiallyUnsupported
	StatusTextWHOISPrivate            string = StatusTextPotentiallyUnsupported
	StatusTextWHOISProxy              string = StatusTextPotentiallyUnsupported
	StatusTextWHOISRemoved            string = StatusTextPotentiallyUnsupported
	StatusTextWHOISRenewProhibited    string = StatusTextPotentiallyUnsupported
	StatusTextWHOISTransferProhibited string = StatusTextPotentiallyUnsupported
	StatusTextWHOISUpdateProhibited   string = StatusTextPotentiallyUnsupported
	StatusTextWHOISValidated          string = StatusTextPotentiallyUnsupported
)

// Descriptions associated with metadata from WHOIS and RDAP sources.
const (
	StatusDescriptionActive                   string = "Signifies that the domain name is published in DNS."
	StatusDescriptionAddPeriod                string = "This grace period is provided after the initial registration of the object. If the object is deleted by the client during this period, the server provides a credit to the client for the cost of the registration."
	StatusDescriptionAssociated               string = "The object instance is associated with other object instances in the registry. This is most commonly used to signify that a nameserver is associated with a domain or that an entity is associated with a network resource or domain."
	StatusDescriptionAutoRenewPeriod          string = "This grace period is provided after an object registration period expires and is extended (renewed) automatically by the server. If the object is deleted by the client during this period, the server provides a credit to the client for the cost of the auto renewal."
	StatusDescriptionClientDeleteProhibited   string = "The client requested that requests to delete the object MUST be rejected."
	StatusDescriptionClientHold               string = "The client requested that the DNS delegation information MUST NOT be published for the object."
	StatusDescriptionClientRenewProhibited    string = "The client requested that requests to renew the object MUST be rejected."
	StatusDescriptionClientTransferProhibited string = "The client requested that requests to transfer the object MUST be rejected."
	StatusDescriptionClientUpdateProhibited   string = "The client requested that requests to update the object (other than to remove this status) MUST be rejected."
	StatusDescriptionDeleteProhibited         string = "Deletion of the registration of the object instance is forbidden. This type of status normally applies to DNR domain names."
	StatusDescriptionInactive                 string = "The object instance is not in use. See 'active' status."
	StatusDescriptionLocked                   string = "Changes to the object instance cannot be made, including the association of other object instances."
	StatusDescriptionObscured                 string = "Some of the information of the object instance has been altered for the purposes of not readily revealing the actual information of the object instance. This is most commonly applied to entities."
	StatusDescriptionPendingCreate            string = "A request has been received for the creation of the object instance, but this action is not yet complete."
	StatusDescriptionPendingDelete            string = "A request has been received for the deletion or removal of the object instance, but this action is not yet complete. For domains, this might mean that the name is no longer published in DNS but has not yet been purged from the registry database."
	StatusDescriptionPendingRenew             string = "A request has been received for the renewal of the object instance, but this action is not yet complete."
	StatusDescriptionPendingRestore           string = "An object is in the process of being restored after being in the redemption period state."
	StatusDescriptionPendingTransfer          string = "A request has been received for the transfer of the object instance, but this action is not yet complete."
	StatusDescriptionPendingUpdate            string = "A request has been received for the update or modification of the object instance, but this action is not yet complete."
	StatusDescriptionPrivate                  string = "The information of the object instance is not designated for public consumption. This is most commonly applied to entities."
	StatusDescriptionProxy                    string = "The registration of the object instance has been performed by a third party. This is most commonly applied to entities."
	StatusDescriptionRedemptionPeriod         string = "A delete has been received, but the object has not yet been purged because an opportunity exists to restore the object and abort the deletion process."
	StatusDescriptionRemoved                  string = "Some of the information of the object instance has not been made available and has been removed. This is most commonly applied to entities."
	StatusDescriptionRenewPeriod              string = "This grace period is provided after an object registration period is explicitly extended (renewed) by the client. If the object is deleted by the client during this period, the server provides a credit to the client for the cost of the renewal."
	StatusDescriptionRenewProhibited          string = "Renewal or reregistration of the object instance is forbidden."
	StatusDescriptionServerDeleteProhibited   string = "The server set the status so that requests to delete the object MUST be rejected."
	StatusDescriptionServerHold               string = "The server set the status so that DNS delegation information MUST NOT be published for the object."
	StatusDescriptionServerRenewProhibited    string = "The server set the status so that requests to renew the object MUST be rejected."
	StatusDescriptionServerTransferProhibited string = "The server set the status so that requests to transfer the object MUST be rejected."
	StatusDescriptionServerUpdateProhibited   string = "The server set the status so that requests to update the object (other than to remove this status) MUST be rejected."
	StatusDescriptionTransferPeriod           string = "This grace period is provided after the successful transfer of object registration sponsorship from one client to another client. If the object is deleted by the client during this period, the server provides a credit to the client for the cost of the transfer."
	StatusDescriptionTransferProhibited       string = "Transfers of the registration from one registrar to another are forbidden. This type of status normally applies to DNR domain names."
	StatusDescriptionUpdateProhibited         string = "Updates to the object instance are forbidden."
	StatusDescriptionValidated                string = "Signifies that the data of the object instance has been found to be accurate. This type of status is usually found on entity object instances to note the validity of identifying contact information."
)
