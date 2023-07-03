package accountroles

import types "github.com/thunderhead-labs/mls-flip/chainflip/types"

func MakeEnableSwappingCall() types.RuntimeCall {
	return types.RuntimeCall{
		IsAccountRoles: true,
		AsAccountRolesField0: &types.PalletCfAccountRolesPalletCall{
			IsEnableSwapping: true,
		},
	}
}

// Bypass the Swapping Enabled check. This allows governance to enable swapping
// features for some controlled accounts.
func MakeGovRegisterAccountRoleCall(account0 [32]byte, role1 types.AccountRole) types.RuntimeCall {
	return types.RuntimeCall{
		IsAccountRoles: true,
		AsAccountRolesField0: &types.PalletCfAccountRolesPalletCall{
			IsGovRegisterAccountRole:         true,
			AsGovRegisterAccountRoleAccount0: account0,
			AsGovRegisterAccountRoleRole1:    role1,
		},
	}
}
