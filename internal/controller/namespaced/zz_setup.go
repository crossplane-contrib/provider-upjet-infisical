// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	appconnectionadcs "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionadcs"
	appconnectionaws "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionaws"
	appconnectionazureappconfiguration "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionazureappconfiguration"
	appconnectionazureblobstorage "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionazureblobstorage"
	appconnectionazureclientsecrets "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionazureclientsecrets"
	appconnectionazuredevops "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionazuredevops"
	appconnectionazurekeyvault "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionazurekeyvault"
	appconnectionbitbucket "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionbitbucket"
	appconnectionchef "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionchef"
	appconnectioncircleci "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectioncircleci"
	appconnectioncloudflare "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectioncloudflare"
	appconnectiondatabricks "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectiondatabricks"
	appconnectiondatadog "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectiondatadog"
	appconnectiondigicert "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectiondigicert"
	appconnectionf5bigip "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionf5bigip"
	appconnectionflyio "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionflyio"
	appconnectiongcp "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectiongcp"
	appconnectiongithub "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectiongithub"
	appconnectiongitlab "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectiongitlab"
	appconnectionhashicorpvault "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionhashicorpvault"
	appconnectionkemploadmaster "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionkemploadmaster"
	appconnectionldap "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionldap"
	appconnectionlitellm "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionlitellm"
	appconnectionmssql "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionmssql"
	appconnectionmysql "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionmysql"
	appconnectionnetscaler "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionnetscaler"
	appconnectionnutanixprismcentral "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionnutanixprismcentral"
	appconnectiononepassword "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectiononepassword"
	appconnectionoracledb "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionoracledb"
	appconnectionpaloaltonetworks "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionpaloaltonetworks"
	appconnectionpostgres "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionpostgres"
	appconnectionrender "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionrender"
	appconnectionspacelift "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionspacelift"
	appconnectionssh "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionssh"
	appconnectionsupabase "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionsupabase"
	appconnectionwinrm "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/appconnection/appconnectionwinrm"
	awscertificatemanager "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certificatesync/awscertificatemanager"
	awselasticloadbalancer "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certificatesync/awselasticloadbalancer"
	awssecretsmanager "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certificatesync/awssecretsmanager"
	azurekeyvault "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certificatesync/azurekeyvault"
	certificate "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certificatesync/certificate"
	chef "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certificatesync/chef"
	cloudflarecustomcertificate "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certificatesync/cloudflarecustomcertificate"
	f5bigip "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certificatesync/f5bigip"
	gcpcertificatemanager "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certificatesync/gcpcertificatemanager"
	kemploadmaster "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certificatesync/kemploadmaster"
	linuxserver "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certificatesync/linuxserver"
	netscaler "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certificatesync/netscaler"
	nutanixprismcentral "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certificatesync/nutanixprismcentral"
	paloaltonetworks "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certificatesync/paloaltonetworks"
	paloaltonetworksssltlsprofile "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certificatesync/paloaltonetworksssltlsprofile"
	windowsserver "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certificatesync/windowsserver"
	application "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certmanager/application"
	applicationapprovalpolicy "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certmanager/applicationapprovalpolicy"
	applicationgroup "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certmanager/applicationgroup"
	applicationidentity "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certmanager/applicationidentity"
	applicationprofile "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certmanager/applicationprofile"
	applicationuser "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certmanager/applicationuser"
	cacertificate "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certmanager/cacertificate"
	certificatecertmanager "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certmanager/certificate"
	certificatepolicy "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certmanager/certificatepolicy"
	certificateprofile "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certmanager/certificateprofile"
	externalcaacme "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certmanager/externalcaacme"
	externalcaadcs "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certmanager/externalcaadcs"
	externalcadigicert "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certmanager/externalcadigicert"
	externalcamicrosoftadcs "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certmanager/externalcamicrosoftadcs"
	group "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certmanager/group"
	identity "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certmanager/identity"
	internalca "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certmanager/internalca"
	user "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/certmanager/user"
	awsiam "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/dynamicsecret/awsiam"
	kubernetes "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/dynamicsecret/kubernetes"
	mongoatlas "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/dynamicsecret/mongoatlas"
	mongodb "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/dynamicsecret/mongodb"
	openrouter "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/dynamicsecret/openrouter"
	sqldatabase "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/dynamicsecret/sqldatabase"
	enrollmenttoken "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/gateway/enrollmenttoken"
	gateway "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/gateway/gateway"
	groupgroup "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/group/group"
	groupmachineidentity "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/group/groupmachineidentity"
	groupuser "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/group/groupuser"
	awsauth "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/identity/awsauth"
	azureauth "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/identity/azureauth"
	gcpauth "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/identity/gcpauth"
	identityidentity "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/identity/identity"
	jwtauth "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/identity/jwtauth"
	kubernetesauth "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/identity/kubernetesauth"
	kubernetesauthtemplate "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/identity/kubernetesauthtemplate"
	oidcauth "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/identity/oidcauth"
	oidcauthtemplate "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/identity/oidcauthtemplate"
	tlscertauth "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/identity/tlscertauth"
	tokenauth "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/identity/tokenauth"
	tokenauthtoken "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/identity/tokenauthtoken"
	universalauth "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/identity/universalauth"
	universalauthclientsecret "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/identity/universalauthclientsecret"
	externalaws "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/kms/externalaws"
	key "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/kms/key"
	alert "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/organization/alert"
	emaildomain "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/organization/emaildomain"
	emaildomainverification "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/organization/emaildomainverification"
	role "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/organization/role"
	ssoldap "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/organization/ssoldap"
	ssoldapgroupmap "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/organization/ssoldapgroupmap"
	ssooidc "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/organization/ssooidc"
	ssosaml "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/organization/ssosaml"
	ssosettings "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/organization/ssosettings"
	suborganization "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/organization/suborganization"
	suborganizationgroup "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/organization/suborganizationgroup"
	accountawsiam "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/pam/accountawsiam"
	accountgroup "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/pam/accountgroup"
	accountidentity "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/pam/accountidentity"
	accountkubernetes "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/pam/accountkubernetes"
	accountmongodb "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/pam/accountmongodb"
	accountpostgres "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/pam/accountpostgres"
	accountssh "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/pam/accountssh"
	accounttemplate "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/pam/accounttemplate"
	accountuser "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/pam/accountuser"
	accountwindowsad "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/pam/accountwindowsad"
	folder "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/pam/folder"
	folderapprovalpolicy "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/pam/folderapprovalpolicy"
	foldergroup "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/pam/foldergroup"
	folderidentity "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/pam/folderidentity"
	folderuser "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/pam/folderuser"
	grouppam "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/pam/group"
	identitypam "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/pam/identity"
	userpam "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/pam/user"
	accessapprovalpolicy "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/project/accessapprovalpolicy"
	project "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/project/project"
	projectenvironment "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/project/projectenvironment"
	projectgroup "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/project/projectgroup"
	projectidentity "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/project/projectidentity"
	projectrole "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/project/projectrole"
	projectscopedidentity "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/project/projectscopedidentity"
	projecttemplate "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/project/projecttemplate"
	projectuser "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/project/projectuser"
	secretapprovalpolicy "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/project/secretapprovalpolicy"
	webhook "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/project/webhook"
	providerconfig "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/providerconfig"
	secret "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secret/secret"
	secretfolder "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secret/secretfolder"
	secretimport "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secret/secretimport"
	secrettag "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secret/secrettag"
	secretvalidationruledynamicsecrets "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secret/secretvalidationruledynamicsecrets"
	secretvalidationrulesecretrotations "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secret/secretvalidationrulesecretrotations"
	secretvalidationrulestaticsecrets "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secret/secretvalidationrulestaticsecrets"
	secretrotationauth0clientsecret "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretrotation/secretrotationauth0clientsecret"
	secretrotationawsiamusersecret "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretrotation/secretrotationawsiamusersecret"
	secretrotationazureclientsecret "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretrotation/secretrotationazureclientsecret"
	secretrotationdatadogapikey "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretrotation/secretrotationdatadogapikey"
	secretrotationgcpserviceaccountkey "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretrotation/secretrotationgcpserviceaccountkey"
	secretrotationldappassword "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretrotation/secretrotationldappassword"
	secretrotationlitellmapikey "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretrotation/secretrotationlitellmapikey"
	secretrotationmssqlcredentials "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretrotation/secretrotationmssqlcredentials"
	secretrotationmysqlcredentials "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretrotation/secretrotationmysqlcredentials"
	secretrotationoracledbcredentials "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretrotation/secretrotationoracledbcredentials"
	secretrotationpostgrescredentials "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretrotation/secretrotationpostgrescredentials"
	secretsyncawsparameterstore "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretsync/secretsyncawsparameterstore"
	secretsyncawssecretsmanager "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretsync/secretsyncawssecretsmanager"
	secretsyncazureappconfiguration "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretsync/secretsyncazureappconfiguration"
	secretsyncazuredevops "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretsync/secretsyncazuredevops"
	secretsyncazurekeyvault "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretsync/secretsyncazurekeyvault"
	secretsyncbitbucket "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretsync/secretsyncbitbucket"
	secretsynccircleci "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretsync/secretsynccircleci"
	secretsynccloudflarepages "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretsync/secretsynccloudflarepages"
	secretsynccloudflareworkers "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretsync/secretsynccloudflareworkers"
	secretsyncdatabricks "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretsync/secretsyncdatabricks"
	secretsyncflyio "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretsync/secretsyncflyio"
	secretsyncgcpsecretmanager "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretsync/secretsyncgcpsecretmanager"
	secretsyncgithub "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretsync/secretsyncgithub"
	secretsyncgitlab "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretsync/secretsyncgitlab"
	secretsynconepassword "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretsync/secretsynconepassword"
	secretsyncrender "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretsync/secretsyncrender"
	secretsyncspacelift "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretsync/secretsyncspacelift"
	secretsyncsupabase "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/namespaced/secretsync/secretsyncsupabase"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		appconnectionadcs.Setup,
		appconnectionaws.Setup,
		appconnectionazureappconfiguration.Setup,
		appconnectionazureblobstorage.Setup,
		appconnectionazureclientsecrets.Setup,
		appconnectionazuredevops.Setup,
		appconnectionazurekeyvault.Setup,
		appconnectionbitbucket.Setup,
		appconnectionchef.Setup,
		appconnectioncircleci.Setup,
		appconnectioncloudflare.Setup,
		appconnectiondatabricks.Setup,
		appconnectiondatadog.Setup,
		appconnectiondigicert.Setup,
		appconnectionf5bigip.Setup,
		appconnectionflyio.Setup,
		appconnectiongcp.Setup,
		appconnectiongithub.Setup,
		appconnectiongitlab.Setup,
		appconnectionhashicorpvault.Setup,
		appconnectionkemploadmaster.Setup,
		appconnectionldap.Setup,
		appconnectionlitellm.Setup,
		appconnectionmssql.Setup,
		appconnectionmysql.Setup,
		appconnectionnetscaler.Setup,
		appconnectionnutanixprismcentral.Setup,
		appconnectiononepassword.Setup,
		appconnectionoracledb.Setup,
		appconnectionpaloaltonetworks.Setup,
		appconnectionpostgres.Setup,
		appconnectionrender.Setup,
		appconnectionspacelift.Setup,
		appconnectionssh.Setup,
		appconnectionsupabase.Setup,
		appconnectionwinrm.Setup,
		awscertificatemanager.Setup,
		awselasticloadbalancer.Setup,
		awssecretsmanager.Setup,
		azurekeyvault.Setup,
		certificate.Setup,
		chef.Setup,
		cloudflarecustomcertificate.Setup,
		f5bigip.Setup,
		gcpcertificatemanager.Setup,
		kemploadmaster.Setup,
		linuxserver.Setup,
		netscaler.Setup,
		nutanixprismcentral.Setup,
		paloaltonetworks.Setup,
		paloaltonetworksssltlsprofile.Setup,
		windowsserver.Setup,
		application.Setup,
		applicationapprovalpolicy.Setup,
		applicationgroup.Setup,
		applicationidentity.Setup,
		applicationprofile.Setup,
		applicationuser.Setup,
		cacertificate.Setup,
		certificatecertmanager.Setup,
		certificatepolicy.Setup,
		certificateprofile.Setup,
		externalcaacme.Setup,
		externalcaadcs.Setup,
		externalcadigicert.Setup,
		externalcamicrosoftadcs.Setup,
		group.Setup,
		identity.Setup,
		internalca.Setup,
		user.Setup,
		awsiam.Setup,
		kubernetes.Setup,
		mongoatlas.Setup,
		mongodb.Setup,
		openrouter.Setup,
		sqldatabase.Setup,
		enrollmenttoken.Setup,
		gateway.Setup,
		groupgroup.Setup,
		groupmachineidentity.Setup,
		groupuser.Setup,
		awsauth.Setup,
		azureauth.Setup,
		gcpauth.Setup,
		identityidentity.Setup,
		jwtauth.Setup,
		kubernetesauth.Setup,
		kubernetesauthtemplate.Setup,
		oidcauth.Setup,
		oidcauthtemplate.Setup,
		tlscertauth.Setup,
		tokenauth.Setup,
		tokenauthtoken.Setup,
		universalauth.Setup,
		universalauthclientsecret.Setup,
		externalaws.Setup,
		key.Setup,
		alert.Setup,
		emaildomain.Setup,
		emaildomainverification.Setup,
		role.Setup,
		ssoldap.Setup,
		ssoldapgroupmap.Setup,
		ssooidc.Setup,
		ssosaml.Setup,
		ssosettings.Setup,
		suborganization.Setup,
		suborganizationgroup.Setup,
		accountawsiam.Setup,
		accountgroup.Setup,
		accountidentity.Setup,
		accountkubernetes.Setup,
		accountmongodb.Setup,
		accountpostgres.Setup,
		accountssh.Setup,
		accounttemplate.Setup,
		accountuser.Setup,
		accountwindowsad.Setup,
		folder.Setup,
		folderapprovalpolicy.Setup,
		foldergroup.Setup,
		folderidentity.Setup,
		folderuser.Setup,
		grouppam.Setup,
		identitypam.Setup,
		userpam.Setup,
		accessapprovalpolicy.Setup,
		project.Setup,
		projectenvironment.Setup,
		projectgroup.Setup,
		projectidentity.Setup,
		projectrole.Setup,
		projectscopedidentity.Setup,
		projecttemplate.Setup,
		projectuser.Setup,
		secretapprovalpolicy.Setup,
		webhook.Setup,
		providerconfig.Setup,
		secret.Setup,
		secretfolder.Setup,
		secretimport.Setup,
		secrettag.Setup,
		secretvalidationruledynamicsecrets.Setup,
		secretvalidationrulesecretrotations.Setup,
		secretvalidationrulestaticsecrets.Setup,
		secretrotationauth0clientsecret.Setup,
		secretrotationawsiamusersecret.Setup,
		secretrotationazureclientsecret.Setup,
		secretrotationdatadogapikey.Setup,
		secretrotationgcpserviceaccountkey.Setup,
		secretrotationldappassword.Setup,
		secretrotationlitellmapikey.Setup,
		secretrotationmssqlcredentials.Setup,
		secretrotationmysqlcredentials.Setup,
		secretrotationoracledbcredentials.Setup,
		secretrotationpostgrescredentials.Setup,
		secretsyncawsparameterstore.Setup,
		secretsyncawssecretsmanager.Setup,
		secretsyncazureappconfiguration.Setup,
		secretsyncazuredevops.Setup,
		secretsyncazurekeyvault.Setup,
		secretsyncbitbucket.Setup,
		secretsynccircleci.Setup,
		secretsynccloudflarepages.Setup,
		secretsynccloudflareworkers.Setup,
		secretsyncdatabricks.Setup,
		secretsyncflyio.Setup,
		secretsyncgcpsecretmanager.Setup,
		secretsyncgithub.Setup,
		secretsyncgitlab.Setup,
		secretsynconepassword.Setup,
		secretsyncrender.Setup,
		secretsyncspacelift.Setup,
		secretsyncsupabase.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		appconnectionadcs.SetupGated,
		appconnectionaws.SetupGated,
		appconnectionazureappconfiguration.SetupGated,
		appconnectionazureblobstorage.SetupGated,
		appconnectionazureclientsecrets.SetupGated,
		appconnectionazuredevops.SetupGated,
		appconnectionazurekeyvault.SetupGated,
		appconnectionbitbucket.SetupGated,
		appconnectionchef.SetupGated,
		appconnectioncircleci.SetupGated,
		appconnectioncloudflare.SetupGated,
		appconnectiondatabricks.SetupGated,
		appconnectiondatadog.SetupGated,
		appconnectiondigicert.SetupGated,
		appconnectionf5bigip.SetupGated,
		appconnectionflyio.SetupGated,
		appconnectiongcp.SetupGated,
		appconnectiongithub.SetupGated,
		appconnectiongitlab.SetupGated,
		appconnectionhashicorpvault.SetupGated,
		appconnectionkemploadmaster.SetupGated,
		appconnectionldap.SetupGated,
		appconnectionlitellm.SetupGated,
		appconnectionmssql.SetupGated,
		appconnectionmysql.SetupGated,
		appconnectionnetscaler.SetupGated,
		appconnectionnutanixprismcentral.SetupGated,
		appconnectiononepassword.SetupGated,
		appconnectionoracledb.SetupGated,
		appconnectionpaloaltonetworks.SetupGated,
		appconnectionpostgres.SetupGated,
		appconnectionrender.SetupGated,
		appconnectionspacelift.SetupGated,
		appconnectionssh.SetupGated,
		appconnectionsupabase.SetupGated,
		appconnectionwinrm.SetupGated,
		awscertificatemanager.SetupGated,
		awselasticloadbalancer.SetupGated,
		awssecretsmanager.SetupGated,
		azurekeyvault.SetupGated,
		certificate.SetupGated,
		chef.SetupGated,
		cloudflarecustomcertificate.SetupGated,
		f5bigip.SetupGated,
		gcpcertificatemanager.SetupGated,
		kemploadmaster.SetupGated,
		linuxserver.SetupGated,
		netscaler.SetupGated,
		nutanixprismcentral.SetupGated,
		paloaltonetworks.SetupGated,
		paloaltonetworksssltlsprofile.SetupGated,
		windowsserver.SetupGated,
		application.SetupGated,
		applicationapprovalpolicy.SetupGated,
		applicationgroup.SetupGated,
		applicationidentity.SetupGated,
		applicationprofile.SetupGated,
		applicationuser.SetupGated,
		cacertificate.SetupGated,
		certificatecertmanager.SetupGated,
		certificatepolicy.SetupGated,
		certificateprofile.SetupGated,
		externalcaacme.SetupGated,
		externalcaadcs.SetupGated,
		externalcadigicert.SetupGated,
		externalcamicrosoftadcs.SetupGated,
		group.SetupGated,
		identity.SetupGated,
		internalca.SetupGated,
		user.SetupGated,
		awsiam.SetupGated,
		kubernetes.SetupGated,
		mongoatlas.SetupGated,
		mongodb.SetupGated,
		openrouter.SetupGated,
		sqldatabase.SetupGated,
		enrollmenttoken.SetupGated,
		gateway.SetupGated,
		groupgroup.SetupGated,
		groupmachineidentity.SetupGated,
		groupuser.SetupGated,
		awsauth.SetupGated,
		azureauth.SetupGated,
		gcpauth.SetupGated,
		identityidentity.SetupGated,
		jwtauth.SetupGated,
		kubernetesauth.SetupGated,
		kubernetesauthtemplate.SetupGated,
		oidcauth.SetupGated,
		oidcauthtemplate.SetupGated,
		tlscertauth.SetupGated,
		tokenauth.SetupGated,
		tokenauthtoken.SetupGated,
		universalauth.SetupGated,
		universalauthclientsecret.SetupGated,
		externalaws.SetupGated,
		key.SetupGated,
		alert.SetupGated,
		emaildomain.SetupGated,
		emaildomainverification.SetupGated,
		role.SetupGated,
		ssoldap.SetupGated,
		ssoldapgroupmap.SetupGated,
		ssooidc.SetupGated,
		ssosaml.SetupGated,
		ssosettings.SetupGated,
		suborganization.SetupGated,
		suborganizationgroup.SetupGated,
		accountawsiam.SetupGated,
		accountgroup.SetupGated,
		accountidentity.SetupGated,
		accountkubernetes.SetupGated,
		accountmongodb.SetupGated,
		accountpostgres.SetupGated,
		accountssh.SetupGated,
		accounttemplate.SetupGated,
		accountuser.SetupGated,
		accountwindowsad.SetupGated,
		folder.SetupGated,
		folderapprovalpolicy.SetupGated,
		foldergroup.SetupGated,
		folderidentity.SetupGated,
		folderuser.SetupGated,
		grouppam.SetupGated,
		identitypam.SetupGated,
		userpam.SetupGated,
		accessapprovalpolicy.SetupGated,
		project.SetupGated,
		projectenvironment.SetupGated,
		projectgroup.SetupGated,
		projectidentity.SetupGated,
		projectrole.SetupGated,
		projectscopedidentity.SetupGated,
		projecttemplate.SetupGated,
		projectuser.SetupGated,
		secretapprovalpolicy.SetupGated,
		webhook.SetupGated,
		providerconfig.SetupGated,
		secret.SetupGated,
		secretfolder.SetupGated,
		secretimport.SetupGated,
		secrettag.SetupGated,
		secretvalidationruledynamicsecrets.SetupGated,
		secretvalidationrulesecretrotations.SetupGated,
		secretvalidationrulestaticsecrets.SetupGated,
		secretrotationauth0clientsecret.SetupGated,
		secretrotationawsiamusersecret.SetupGated,
		secretrotationazureclientsecret.SetupGated,
		secretrotationdatadogapikey.SetupGated,
		secretrotationgcpserviceaccountkey.SetupGated,
		secretrotationldappassword.SetupGated,
		secretrotationlitellmapikey.SetupGated,
		secretrotationmssqlcredentials.SetupGated,
		secretrotationmysqlcredentials.SetupGated,
		secretrotationoracledbcredentials.SetupGated,
		secretrotationpostgrescredentials.SetupGated,
		secretsyncawsparameterstore.SetupGated,
		secretsyncawssecretsmanager.SetupGated,
		secretsyncazureappconfiguration.SetupGated,
		secretsyncazuredevops.SetupGated,
		secretsyncazurekeyvault.SetupGated,
		secretsyncbitbucket.SetupGated,
		secretsynccircleci.SetupGated,
		secretsynccloudflarepages.SetupGated,
		secretsynccloudflareworkers.SetupGated,
		secretsyncdatabricks.SetupGated,
		secretsyncflyio.SetupGated,
		secretsyncgcpsecretmanager.SetupGated,
		secretsyncgithub.SetupGated,
		secretsyncgitlab.SetupGated,
		secretsynconepassword.SetupGated,
		secretsyncrender.SetupGated,
		secretsyncspacelift.SetupGated,
		secretsyncsupabase.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		appconnectionadcs.SetupWebhookWithManager,
		appconnectionaws.SetupWebhookWithManager,
		appconnectionazureappconfiguration.SetupWebhookWithManager,
		appconnectionazureblobstorage.SetupWebhookWithManager,
		appconnectionazureclientsecrets.SetupWebhookWithManager,
		appconnectionazuredevops.SetupWebhookWithManager,
		appconnectionazurekeyvault.SetupWebhookWithManager,
		appconnectionbitbucket.SetupWebhookWithManager,
		appconnectionchef.SetupWebhookWithManager,
		appconnectioncircleci.SetupWebhookWithManager,
		appconnectioncloudflare.SetupWebhookWithManager,
		appconnectiondatabricks.SetupWebhookWithManager,
		appconnectiondatadog.SetupWebhookWithManager,
		appconnectiondigicert.SetupWebhookWithManager,
		appconnectionf5bigip.SetupWebhookWithManager,
		appconnectionflyio.SetupWebhookWithManager,
		appconnectiongcp.SetupWebhookWithManager,
		appconnectiongithub.SetupWebhookWithManager,
		appconnectiongitlab.SetupWebhookWithManager,
		appconnectionhashicorpvault.SetupWebhookWithManager,
		appconnectionkemploadmaster.SetupWebhookWithManager,
		appconnectionldap.SetupWebhookWithManager,
		appconnectionlitellm.SetupWebhookWithManager,
		appconnectionmssql.SetupWebhookWithManager,
		appconnectionmysql.SetupWebhookWithManager,
		appconnectionnetscaler.SetupWebhookWithManager,
		appconnectionnutanixprismcentral.SetupWebhookWithManager,
		appconnectiononepassword.SetupWebhookWithManager,
		appconnectionoracledb.SetupWebhookWithManager,
		appconnectionpaloaltonetworks.SetupWebhookWithManager,
		appconnectionpostgres.SetupWebhookWithManager,
		appconnectionrender.SetupWebhookWithManager,
		appconnectionspacelift.SetupWebhookWithManager,
		appconnectionssh.SetupWebhookWithManager,
		appconnectionsupabase.SetupWebhookWithManager,
		appconnectionwinrm.SetupWebhookWithManager,
		awscertificatemanager.SetupWebhookWithManager,
		awselasticloadbalancer.SetupWebhookWithManager,
		awssecretsmanager.SetupWebhookWithManager,
		azurekeyvault.SetupWebhookWithManager,
		certificate.SetupWebhookWithManager,
		chef.SetupWebhookWithManager,
		cloudflarecustomcertificate.SetupWebhookWithManager,
		f5bigip.SetupWebhookWithManager,
		gcpcertificatemanager.SetupWebhookWithManager,
		kemploadmaster.SetupWebhookWithManager,
		linuxserver.SetupWebhookWithManager,
		netscaler.SetupWebhookWithManager,
		nutanixprismcentral.SetupWebhookWithManager,
		paloaltonetworks.SetupWebhookWithManager,
		paloaltonetworksssltlsprofile.SetupWebhookWithManager,
		windowsserver.SetupWebhookWithManager,
		application.SetupWebhookWithManager,
		applicationapprovalpolicy.SetupWebhookWithManager,
		applicationgroup.SetupWebhookWithManager,
		applicationidentity.SetupWebhookWithManager,
		applicationprofile.SetupWebhookWithManager,
		applicationuser.SetupWebhookWithManager,
		cacertificate.SetupWebhookWithManager,
		certificatecertmanager.SetupWebhookWithManager,
		certificatepolicy.SetupWebhookWithManager,
		certificateprofile.SetupWebhookWithManager,
		externalcaacme.SetupWebhookWithManager,
		externalcaadcs.SetupWebhookWithManager,
		externalcadigicert.SetupWebhookWithManager,
		externalcamicrosoftadcs.SetupWebhookWithManager,
		group.SetupWebhookWithManager,
		identity.SetupWebhookWithManager,
		internalca.SetupWebhookWithManager,
		user.SetupWebhookWithManager,
		awsiam.SetupWebhookWithManager,
		kubernetes.SetupWebhookWithManager,
		mongoatlas.SetupWebhookWithManager,
		mongodb.SetupWebhookWithManager,
		openrouter.SetupWebhookWithManager,
		sqldatabase.SetupWebhookWithManager,
		enrollmenttoken.SetupWebhookWithManager,
		gateway.SetupWebhookWithManager,
		groupgroup.SetupWebhookWithManager,
		groupmachineidentity.SetupWebhookWithManager,
		groupuser.SetupWebhookWithManager,
		awsauth.SetupWebhookWithManager,
		azureauth.SetupWebhookWithManager,
		gcpauth.SetupWebhookWithManager,
		identityidentity.SetupWebhookWithManager,
		jwtauth.SetupWebhookWithManager,
		kubernetesauth.SetupWebhookWithManager,
		kubernetesauthtemplate.SetupWebhookWithManager,
		oidcauth.SetupWebhookWithManager,
		oidcauthtemplate.SetupWebhookWithManager,
		tlscertauth.SetupWebhookWithManager,
		tokenauth.SetupWebhookWithManager,
		tokenauthtoken.SetupWebhookWithManager,
		universalauth.SetupWebhookWithManager,
		universalauthclientsecret.SetupWebhookWithManager,
		externalaws.SetupWebhookWithManager,
		key.SetupWebhookWithManager,
		alert.SetupWebhookWithManager,
		emaildomain.SetupWebhookWithManager,
		emaildomainverification.SetupWebhookWithManager,
		role.SetupWebhookWithManager,
		ssoldap.SetupWebhookWithManager,
		ssoldapgroupmap.SetupWebhookWithManager,
		ssooidc.SetupWebhookWithManager,
		ssosaml.SetupWebhookWithManager,
		ssosettings.SetupWebhookWithManager,
		suborganization.SetupWebhookWithManager,
		suborganizationgroup.SetupWebhookWithManager,
		accountawsiam.SetupWebhookWithManager,
		accountgroup.SetupWebhookWithManager,
		accountidentity.SetupWebhookWithManager,
		accountkubernetes.SetupWebhookWithManager,
		accountmongodb.SetupWebhookWithManager,
		accountpostgres.SetupWebhookWithManager,
		accountssh.SetupWebhookWithManager,
		accounttemplate.SetupWebhookWithManager,
		accountuser.SetupWebhookWithManager,
		accountwindowsad.SetupWebhookWithManager,
		folder.SetupWebhookWithManager,
		folderapprovalpolicy.SetupWebhookWithManager,
		foldergroup.SetupWebhookWithManager,
		folderidentity.SetupWebhookWithManager,
		folderuser.SetupWebhookWithManager,
		grouppam.SetupWebhookWithManager,
		identitypam.SetupWebhookWithManager,
		userpam.SetupWebhookWithManager,
		accessapprovalpolicy.SetupWebhookWithManager,
		project.SetupWebhookWithManager,
		projectenvironment.SetupWebhookWithManager,
		projectgroup.SetupWebhookWithManager,
		projectidentity.SetupWebhookWithManager,
		projectrole.SetupWebhookWithManager,
		projectscopedidentity.SetupWebhookWithManager,
		projecttemplate.SetupWebhookWithManager,
		projectuser.SetupWebhookWithManager,
		secretapprovalpolicy.SetupWebhookWithManager,
		webhook.SetupWebhookWithManager,
		providerconfig.SetupWebhookWithManager,
		secret.SetupWebhookWithManager,
		secretfolder.SetupWebhookWithManager,
		secretimport.SetupWebhookWithManager,
		secrettag.SetupWebhookWithManager,
		secretvalidationruledynamicsecrets.SetupWebhookWithManager,
		secretvalidationrulesecretrotations.SetupWebhookWithManager,
		secretvalidationrulestaticsecrets.SetupWebhookWithManager,
		secretrotationauth0clientsecret.SetupWebhookWithManager,
		secretrotationawsiamusersecret.SetupWebhookWithManager,
		secretrotationazureclientsecret.SetupWebhookWithManager,
		secretrotationdatadogapikey.SetupWebhookWithManager,
		secretrotationgcpserviceaccountkey.SetupWebhookWithManager,
		secretrotationldappassword.SetupWebhookWithManager,
		secretrotationlitellmapikey.SetupWebhookWithManager,
		secretrotationmssqlcredentials.SetupWebhookWithManager,
		secretrotationmysqlcredentials.SetupWebhookWithManager,
		secretrotationoracledbcredentials.SetupWebhookWithManager,
		secretrotationpostgrescredentials.SetupWebhookWithManager,
		secretsyncawsparameterstore.SetupWebhookWithManager,
		secretsyncawssecretsmanager.SetupWebhookWithManager,
		secretsyncazureappconfiguration.SetupWebhookWithManager,
		secretsyncazuredevops.SetupWebhookWithManager,
		secretsyncazurekeyvault.SetupWebhookWithManager,
		secretsyncbitbucket.SetupWebhookWithManager,
		secretsynccircleci.SetupWebhookWithManager,
		secretsynccloudflarepages.SetupWebhookWithManager,
		secretsynccloudflareworkers.SetupWebhookWithManager,
		secretsyncdatabricks.SetupWebhookWithManager,
		secretsyncflyio.SetupWebhookWithManager,
		secretsyncgcpsecretmanager.SetupWebhookWithManager,
		secretsyncgithub.SetupWebhookWithManager,
		secretsyncgitlab.SetupWebhookWithManager,
		secretsynconepassword.SetupWebhookWithManager,
		secretsyncrender.SetupWebhookWithManager,
		secretsyncspacelift.SetupWebhookWithManager,
		secretsyncsupabase.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
