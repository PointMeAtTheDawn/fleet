package tables

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUp_20261207133334(t *testing.T) {
	db := applyUpToPrev(t)

	for hostID, verified := range map[int]bool{1: false, 2: true, 3: false} {
		execNoErr(t, db, `INSERT INTO microsoft_compliance_partner_host_statuses (host_id, device_id, user_principal_name, verified) VALUES (?, ?, '', ?)`,
			hostID, fmt.Sprintf("device-%d", hostID), verified)
	}

	applyNext(t, db)

	var hostIDs []int
	require.NoError(t, db.Select(&hostIDs, `SELECT host_id FROM microsoft_compliance_partner_host_statuses ORDER BY host_id`))
	require.Equal(t, []int{2}, hostIDs)
}
