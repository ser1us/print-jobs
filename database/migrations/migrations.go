package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_29_120000_add_social_login_to_users_table", Run: addSocialLoginToUsersTable},
	{Name: "2026_12_29_120100_create_prints_table", Run: createPrintsTable},
	{Name: "2026_12_29_130000_add_decline_reason_to_prints_table", Run: addDeclineReasonToPrintsTable},
	{Name: "2026_12_29_140000_add_access_to_users_table", Run: addAccessToUsersTable},
	{Name: "2026_12_29_140100_create_invites_table", Run: createInvitesTable},
	{Name: "2026_12_29_140200_add_filaments_and_printer_to_prints_table", Run: addFilamentsAndPrinterToPrintsTable},
	{Name: "2026_12_29_150000_add_image_url_to_prints_table", Run: addImageURLToPrintsTable},
	{Name: "2026_12_29_160000_add_is_admin_to_users_table", Run: addIsAdminToUsersTable},
	{Name: "2026_12_29_170000_add_locale_to_users_table", Run: addLocaleToUsersTable},
	{Name: "2026_12_29_180000_drop_social_login_from_users_table", Run: dropSocialLoginFromUsersTable},
	{Name: "2026_12_30_090000_create_passkeys_table", Run: createPasskeysTable},
	{Name: "2026_12_30_100000_create_addresses_table", Run: createAddressesTable},
	{Name: "2026_12_30_100100_add_addresses_to_prints_table", Run: addAddressesToPrintsTable},
	{Name: "2026_12_30_110000_create_comments_table", Run: createCommentsTable},
	{Name: "2026_12_30_110100_create_push_subscriptions_table", Run: createPushSubscriptionsTable},
	{Name: "2026_12_30_120000_create_printers_table", Run: createPrintersTable},
	{Name: "2026_12_30_120100_create_comment_reads_table", Run: createCommentReadsTable},
	{Name: "2026_12_30_120200_add_payment_reminded_at_to_prints_table", Run: addPaymentRemindedAtToPrintsTable},
	{Name: "2026_12_30_130000_add_serial_to_printers_table", Run: addSerialToPrintersTable},
	{Name: "2026_12_30_140000_create_delivery_fees_table", Run: createDeliveryFeesTable},
	{Name: "2026_12_30_140100_add_tracking_code_to_prints_table", Run: addTrackingCodeToPrintsTable},
	{Name: "2026_12_30_150000_add_needed_by_and_quotes_to_prints_table", Run: addNeededByAndQuotesToPrintsTable},
	{Name: "2026_12_31_120000_add_color_wishes_to_prints_table", Run: addColorWishesToPrintsTable},
	{Name: "2026_12_31_170000_add_push_declined_at_to_users_table", Run: addPushDeclinedAtToUsersTable},
}
