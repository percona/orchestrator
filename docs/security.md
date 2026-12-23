# Security

When operating in HTTP mode (API or Web), access to `orchestrator` may be restricted via either:

*  _basic authentication_

   Add the following to `orchestrator`'s configuration file:

        "AuthenticationMethod": "basic",
        "HTTPAuthUser":         "dba_team",
        "HTTPAuthPassword":     "time_for_dinner"

   With `basic` authentication there's just one single credential, and no roles.

   `Orchestrator`'s configuration file contains credentials to your MySQL servers as well as _basic authentication_
   credentials as specified above. Keep it safe (e.g. `chmod 600`).

*  _basic authentication, extended_

   Add the following to `orchestrator`'s configuration file:

        "AuthenticationMethod": "multi",
        "HTTPAuthUser":         "dba_team",
        "HTTPAuthPassword":     "time_for_dinner"

   The `multi` authentication works like `basic`, but also accepts the user `readonly` with any password. The `readonly` user
   is allowed to view all content but unable to perform write operations through the API (such as stopping a replica,
   repointing replicas, discovering new instances etc.)

*  _Headers authentication_

   Authenticates via headers forwarded by reverse proxy (e.g. Apache2 relaying requests to orchestrator).
   Requires:

        "AuthenticationMethod": "proxy",
        "AuthUserHeader": "X-Forwarded-User",

   You will need to configure your reverse proxy to send the name of authenticated user via HTTP header, and
   use same header name as configured by `AuthUserHeader`.

   For example, an Apache2 setup may look like the following:

        RequestHeader unset X-Forwarded-User
        RewriteEngine On
        RewriteCond %{LA-U:REMOTE_USER} (.+)
        RewriteRule .* - [E=RU:%1,NS]
        RequestHeader set X-Forwarded-User %{RU}e

   The `proxy` authentication allows for *roles*. Some users are *Power users* and the rest are just normal users.
   *Power users* are allowed to make changes to the topologies, whereas normal users are in read-only mode.
   To specify the list of known DBAs, use:

        "PowerAuthUsers": [
            "wallace", "gromit", "shaun"
            ],

Or, regardless, you may turn the entire `orchestrator` process to be read only via:


        "ReadOnly": "true",

You may combine `ReadOnly` with any authentication method you like.

## Securing topology polling

`orchestrator` builds its picture of a topology from what each MySQL server it polls reports about itself: its
replication source, replication status, binary log coordinates, GTID sets and server UUID. Failure detection, the
choice of the replica to promote, and the repointing of replicas all rely on these reports. `orchestrator` cannot
verify them: every server it polls is trusted. Run `orchestrator` in an environment where every MySQL server it can
reach is trusted, or restrict which servers it polls and connects to:

*  _Topology TLS with a private CA_

   With the default `MySQLTopologyUseMixedTLS`, TLS is used only for servers that require it. To use TLS for every
   topology server and verify each server's certificate against your own CA, set:

        "MySQLTopologyUseMutualTLS": true,
        "MySQLTopologySSLSkipVerify": false,
        "MySQLTopologySSLCAFile": "PATH_TO_CERT/private-ca.pem",

   Each topology server then needs a certificate issued by that CA for the host name `orchestrator` connects to.
   `MySQLTopologySSLCertFile` and `MySQLTopologySSLPrivateKeyFile` add a client certificate. See [SSL and TLS](ssl-and-tls.md).

*  _Discovery filters_

   By default `orchestrator` discovers servers on its own: replicas from a source's process list (or `SHOW SLAVE HOSTS`
   with `DiscoverByShowSlaveHosts`), and the source each replica names. To turn off this automatic discovery, set:

        "DiscoveryIgnoreReplicaHostnameFilters": [".*"],
        "DiscoveryIgnoreMasterHostnameFilters": [".*"],

   Then add servers with `discover` or `DiscoverySeeds`. You may use narrower patterns instead, see
   [instance filters](configuration-discovery-instance-filters.md). Do not use `DiscoveryIgnoreHostnameFilters` for
   this: it also stops polling of servers `orchestrator` already knows.

   `DiscoveryIgnoreReplicaHostnameFilters` also removes matching servers from the replica list `orchestrator` keeps for
   each server. With `".*"`, do not use `RecoverLockedSemiSyncMaster` or `EnforceExactSemiSyncReplicas`: they find no
   replicas to act on. Before you run `gtid-errant-reset-master` on a server, make sure yourself that it has no
   replicas: the command cannot detect them.

*  _HTTP authentication_

   Anyone who is allowed to make changes through the API can add servers with `discover`. By default no
   `AuthenticationMethod` is set, and everyone who can reach the API is allowed to make changes. Set an
   `AuthenticationMethod` as described above.

*  _Decommissioned servers_

   `orchestrator` keeps polling a server's address until the server is forgotten (`UnseenInstanceForgetHours`,
   240 hours by default). `forget` servers you decommission, so that a new host on a reused address is not polled.
   `forget` prevents rediscovery only for three times `InstancePollSeconds`. After that, a server that still shows up as
   a replica or as the source of a polled server is discovered again, unless the discovery filters above exclude it.
   Remove it from `DiscoverySeeds` too: seeds are added again when `orchestrator` starts.

*  _Replication accounts_

   An account with `REPLICATION SLAVE` can register a replica on a source and open replication sessions, which are
   how `orchestrator` discovers replicas. Protect these accounts like administrative ones.

*  _Promotion rules_

   For servers that must never become a source, use `PromotionIgnoreHostnameFilters`. You may register the `must_not`
   promotion rule instead, but it expires after `CandidateInstanceExpireMinutes` (60 by default), so register it again
   periodically. See [promotion rules](topology-recovery.md#adding-promotion-rules).
