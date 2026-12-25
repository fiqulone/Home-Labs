#!/bin/sh
set -eu
REALM=HL105.LOCAL
HOSTNAME_FQDN=hl105.$REALM
export KRB5_CONFIG=/etc/krb5.conf
export KRB5_KDC_PROFILE=/etc/krb5kdc/kdc.conf
PASSDIR=$(mktemp -d)
chmod 700 "$PASSDIR"
genpass() { head -c 18 /dev/urandom | od -An -tx1 | tr -d ' \n'; }
MASTERPW=$(genpass)
NFSPW=$(genpass)
USERPW=$(genpass)
printf '%s' "$MASTERPW" >"$PASSDIR/master"
printf '%s' "$USERPW" >"$PASSDIR/user"
mkdir -p /etc/krb5kdc /var/lib/krb5kdc /run/rpc_pipefs
cat >"$KRB5_CONFIG" <<EOF
[libdefaults]
default_realm = $REALM
dns_lookup_realm = false
dns_lookup_kdc = false
default_ccache_name = FILE:/tmp/krb5cc
[realms]
$REALM = {
    kdc = 127.0.0.1:88
    admin_server = 127.0.0.1:749
}
[logging]
kdc = FILE:/tmp/krb5kdc.log
admin_server = FILE:/tmp/kadmin.log
EOF
cat >"$KRB5_KDC_PROFILE" <<EOF
[kdcdefaults]
kdc_ports = 88
kdc_tcp_ports = 88
[realms]
$REALM = {
    database_name = /var/lib/krb5kdc/principal
    key_stash_file = /etc/krb5kdc/stash
    max_life = 10h
    max_renewable_life = 7d
}
EOF
kdb5_util create -s -P "$MASTERPW"
printf 'addprinc -pw %s nfs/%s\naddprinc -pw %s host/%s\naddprinc -pw %s nfs/127.0.0.1\naddprinc -pw %s nfs/localhost\naddprinc -pw %s host/localhost\naddprinc -pw %s hl105user@%s\n' "$NFSPW" "$HOSTNAME_FQDN" "$NFSPW" "$HOSTNAME_FQDN" "$NFSPW" "$NFSPW" "$NFSPW" "$USERPW" "$REALM" | kadmin.local
printf 'ktadd -k /etc/krb5.keytab nfs/%s\nktadd -k /etc/krb5.keytab host/%s\nktadd -k /etc/krb5.keytab nfs/127.0.0.1\nktadd -k /etc/krb5.keytab nfs/localhost\nktadd -k /etc/krb5.keytab host/localhost\n' "$HOSTNAME_FQDN" "$HOSTNAME_FQDN" | kadmin.local
chmod 600 /etc/krb5.keytab
krb5kdc
rpc.svcgssd -f -v >/tmp/svcgssd.log 2>&1 &
rpc.gssd -f -v >/tmp/gssd.log 2>&1 &
sleep 2
echo "/srv/v3krb 127.0.0.1(rw,sync,no_subtree_check,no_root_squash,sec=krb5p)" >>/etc/exports
mkdir -p /srv/v3krb /mnt/v3krb
chmod 777 /srv/v3krb
exportfs -ra
kinit -p "hl105user@$REALM" <"$PASSDIR/user"
mount -t nfs 127.0.0.1:/srv/v3krb /mnt/v3krb -o vers=3,proto=tcp,sec=krb5p,hard
grep -E ' /mnt/v3krb nfs .*sec=krb5p(,| )' /proc/mounts >/dev/null
head -c 65536 /dev/urandom >/tmp/krb.input
cp /tmp/krb.input /mnt/v3krb/krb105.bin
sync
expected=$(sha256sum /tmp/krb.input | cut -d' ' -f1)
[ "${#expected}" = 64 ]
[ "$expected" = "$(sha256sum /mnt/v3krb/krb105.bin | cut -d' ' -f1)" ]
[ "$expected" = "$(sha256sum /srv/v3krb/krb105.bin | cut -d' ' -f1)" ]
umount /mnt/v3krb
echo "HL105 KRB5 PASS realm=$REALM sha256=$expected"
