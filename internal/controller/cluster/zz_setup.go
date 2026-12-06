// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	appconnectionadcs "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionadcs"
	appconnectionaws "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionaws"
	appconnectionazureappconfiguration "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionazureappconfiguration"
	appconnectionazureblobstorage "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionazureblobstorage"
	appconnectionazureclientsecrets "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionazureclientsecrets"
	appconnectionazuredevops "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionazuredevops"
	appconnectionazurekeyvault "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionazurekeyvault"
	appconnectionbitbucket "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionbitbucket"
	appconnectionchef "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionchef"
	appconnectioncircleci "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectioncircleci"
	appconnectioncloudflare "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectioncloudflare"
	appconnectiondatabricks "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectiondatabricks"
	appconnectiondatadog "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectiondatadog"
	appconnectiondigicert "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectiondigicert"
	appconnectionf5bigip "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionf5bigip"
	appconnectionflyio "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionflyio"
	appconnectiongcp "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectiongcp"
	appconnectiongithub "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectiongithub"
	appconnectiongitlab "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectiongitlab"
	appconnectionhashicorpvault "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionhashicorpvault"
	appconnectionkemploadmaster "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionkemploadmaster"
	appconnectionldap "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionldap"
	appconnectionlitellm "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionlitellm"
	appconnectionmssql "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionmssql"
	appconnectionmysql "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionmysql"
	appconnectionnetscaler "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionnetscaler"
	appconnectionnutanixprismcentral "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionnutanixprismcentral"
	appconnectiononepassword "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectiononepassword"
	appconnectionoracledb "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionoracledb"
	appconnectionpaloaltonetworks "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionpaloaltonetworks"
	appconnectionpostgres "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionpostgres"
	appconnectionrender "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionrender"
	appconnectionspacelift "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionspacelift"
	appconnectionssh "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionssh"
	appconnectionsupabase "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionsupabase"
	appconnectionwinrm "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/appconnection/appconnectionwinrm"
	awscertificatemanager "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certificatesync/awscertificatemanager"
	awselasticloadbalancer "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certificatesync/awselasticloadbalancer"
	awssecretsmanager "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certificatesync/awssecretsmanager"
	azurekeyvault "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certificatesync/azurekeyvault"
	certificate "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certificatesync/certificate"
	chef "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certificatesync/chef"
	cloudflarecustomcertificate "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certificatesync/cloudflarecustomcertificate"
	f5bigip "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certificatesync/f5bigip"
	gcpcertificatemanager "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certificatesync/gcpcertificatemanager"
	kemploadmaster "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certificatesync/kemploadmaster"
	linuxserver "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certificatesync/linuxserver"
	netscaler "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certificatesync/netscaler"
	nutanixprismcentral "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certificatesync/nutanixprismcentral"
	paloaltonetworks "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certificatesync/paloaltonetworks"
	paloaltonetworksssltlsprofile "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certificatesync/paloaltonetworksssltlsprofile"
	windowsserver "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certificatesync/windowsserver"
	application "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certmanager/application"
	applicationapprovalpolicy "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certmanager/applicationapprovalpolicy"
	applicationgroup "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certmanager/applicationgroup"
	applicationidentity "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certmanager/applicationidentity"
	applicationprofile "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certmanager/applicationprofile"
	applicationuser "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certmanager/applicationuser"
	cacertificate "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certmanager/cacertificate"
	certificatecertmanager "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certmanager/certificate"
	certificatepolicy "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certmanager/certificatepolicy"
	certificateprofile "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certmanager/certificateprofile"
	externalcaacme "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certmanager/externalcaacme"
	externalcaadcs "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certmanager/externalcaadcs"
	externalcadigicert "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certmanager/externalcadigicert"
	externalcamicrosoftadcs "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certmanager/externalcamicrosoftadcs"
	group "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certmanager/group"
	identity "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certmanager/identity"
	internalca "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certmanager/internalca"
	user "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/certmanager/user"
	awsiam "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/dynamicsecret/awsiam"
	kubernetes "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/dynamicsecret/kubernetes"
	mongoatlas "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/dynamicsecret/mongoatlas"
	mongodb "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/dynamicsecret/mongodb"
	openrouter "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/dynamicsecret/openrouter"
	sqldatabase "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/dynamicsecret/sqldatabase"
	enrollmenttoken "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/gateway/enrollmenttoken"
	gateway "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/gateway/gateway"
	groupgroup "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/group/group"
	groupmachineidentity "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/group/groupmachineidentity"
	groupuser "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/group/groupuser"
	awsauth "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/identity/awsauth"
	azureauth "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/identity/azureauth"
	gcpauth "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/identity/gcpauth"
	identityidentity "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/identity/identity"
	jwtauth "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/identity/jwtauth"
	kubernetesauth "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/identity/kubernetesauth"
	kubernetesauthtemplate "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/identity/kubernetesauthtemplate"
	oidcauth "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/identity/oidcauth"
	oidcauthtemplate "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/identity/oidcauthtemplate"
	tlscertauth "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/identity/tlscertauth"
	tokenauth "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/identity/tokenauth"
	tokenauthtoken "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/identity/tokenauthtoken"
	universalauth "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/identity/universalauth"
	universalauthclientsecret "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/identity/universalauthclientsecret"
	externalaws "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/kms/externalaws"
	key "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/kms/key"
	alert "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/organization/alert"
	emaildomain "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/organization/emaildomain"
	emaildomainverification "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/organization/emaildomainverification"
	role "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/organization/role"
	ssoldap "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/organization/ssoldap"
	ssoldapgroupmap "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/organization/ssoldapgroupmap"
	ssooidc "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/organization/ssooidc"
	ssosaml "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/organization/ssosaml"
	ssosettings "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/organization/ssosettings"
	suborganization "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/organization/suborganization"
	suborganizationgroup "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/organization/suborganizationgroup"
	accountawsiam "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/pam/accountawsiam"
	accountgroup "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/pam/accountgroup"
	accountidentity "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/pam/accountidentity"
	accountkubernetes "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/pam/accountkubernetes"
	accountmongodb "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/pam/accountmongodb"
	accountpostgres "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/pam/accountpostgres"
	accountssh "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/pam/accountssh"
	accounttemplate "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/pam/accounttemplate"
	accountuser "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/pam/accountuser"
	accountwindowsad "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/pam/accountwindowsad"
	folder "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/pam/folder"
	folderapprovalpolicy "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/pam/folderapprovalpolicy"
	foldergroup "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/pam/foldergroup"
	folderidentity "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/pam/folderidentity"
	folderuser "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/pam/folderuser"
	grouppam "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/pam/group"
	identitypam "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/pam/identity"
	userpam "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/pam/user"
	accessapprovalpolicy "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/project/accessapprovalpolicy"
	project "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/project/project"
	projectenvironment "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/project/projectenvironment"
	projectgroup "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/project/projectgroup"
	projectidentity "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/project/projectidentity"
	projectrole "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/project/projectrole"
	projectscopedidentity "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/project/projectscopedidentity"
	projecttemplate "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/project/projecttemplate"
	projectuser "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/project/projectuser"
	secretapprovalpolicy "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/project/secretapprovalpolicy"
	webhook "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/project/webhook"
	providerconfig "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/providerconfig"
	secret "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secret/secret"
	secretfolder "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secret/secretfolder"
	secretimport "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secret/secretimport"
	secrettag "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secret/secrettag"
	secretvalidationruledynamicsecrets "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secret/secretvalidationruledynamicsecrets"
	secretvalidationrulesecretrotations "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secret/secretvalidationrulesecretrotations"
	secretvalidationrulestaticsecrets "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secret/secretvalidationrulestaticsecrets"
	secretrotationauth0clientsecret "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretrotation/secretrotationauth0clientsecret"
	secretrotationawsiamusersecret "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretrotation/secretrotationawsiamusersecret"
	secretrotationazureclientsecret "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretrotation/secretrotationazureclientsecret"
	secretrotationdatadogapikey "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretrotation/secretrotationdatadogapikey"
	secretrotationgcpserviceaccountkey "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretrotation/secretrotationgcpserviceaccountkey"
	secretrotationldappassword "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretrotation/secretrotationldappassword"
	secretrotationlitellmapikey "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretrotation/secretrotationlitellmapikey"
	secretrotationmssqlcredentials "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretrotation/secretrotationmssqlcredentials"
	secretrotationmysqlcredentials "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretrotation/secretrotationmysqlcredentials"
	secretrotationoracledbcredentials "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretrotation/secretrotationoracledbcredentials"
	secretrotationpostgrescredentials "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretrotation/secretrotationpostgrescredentials"
	secretsyncawsparameterstore "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretsync/secretsyncawsparameterstore"
	secretsyncawssecretsmanager "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretsync/secretsyncawssecretsmanager"
	secretsyncazureappconfiguration "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretsync/secretsyncazureappconfiguration"
	secretsyncazuredevops "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretsync/secretsyncazuredevops"
	secretsyncazurekeyvault "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretsync/secretsyncazurekeyvault"
	secretsyncbitbucket "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretsync/secretsyncbitbucket"
	secretsynccircleci "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretsync/secretsynccircleci"
	secretsynccloudflarepages "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretsync/secretsynccloudflarepages"
	secretsynccloudflareworkers "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretsync/secretsynccloudflareworkers"
	secretsyncdatabricks "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretsync/secretsyncdatabricks"
	secretsyncflyio "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretsync/secretsyncflyio"
	secretsyncgcpsecretmanager "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretsync/secretsyncgcpsecretmanager"
	secretsyncgithub "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretsync/secretsyncgithub"
	secretsyncgitlab "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretsync/secretsyncgitlab"
	secretsynconepassword "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretsync/secretsynconepassword"
	secretsyncrender "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretsync/secretsyncrender"
	secretsyncspacelift "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretsync/secretsyncspacelift"
	secretsyncsupabase "github.com/crossplane-contrib/provider-upjet-infisical/internal/controller/cluster/secretsync/secretsyncsupabase"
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
