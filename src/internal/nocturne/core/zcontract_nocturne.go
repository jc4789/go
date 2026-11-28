// SPDX-FileCopyrightText: Nocturne contributors
//
// SPDX-License-Identifier: Apache-2.0

// 生成器 host/contract が契約 nocturne.core 1.0 から作った。手で書き換えない。

package core

import (
	"runtime"
	"unsafe"
)

var _ unsafe.Pointer
var _ = runtime.KeepAlive

//go:cgo_import_dynamic internal/nocturne/core._n_result_text n_result_text "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_handle_close n_handle_close "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_handle_kind n_handle_kind "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_handle_duplicate n_handle_duplicate "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_accounts_call n_accounts_call "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_accounts_list n_accounts_list "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_app_launch n_app_launch "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_launch_terminal n_launch_terminal "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_app_result n_app_result "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_app_end_text n_app_end_text "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_app_end_success n_app_end_success "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_app_abort n_app_abort "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_app_stop n_app_stop "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_app_self n_app_self "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_app_parent n_app_parent "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_app_open n_app_open "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_app_id n_app_id "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_app_has_ended n_app_has_ended "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_app_info n_app_info "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_app_stats n_app_stats "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_app_children n_app_children "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_thread_state n_thread_state "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_app_cpu_ns n_app_cpu_ns "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_app_memory n_app_memory "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_system_log_open n_system_log_open "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_argument_count n_argument_count "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_argument n_argument "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_environment_count n_environment_count "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_environment n_environment "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_input n_input "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_output n_output "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_log n_log "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_run_wait n_run_wait "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_find_program n_find_program "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_generation_open n_generation_open "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_generation_watch n_generation_watch "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_audio_open n_audio_open "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_audio_submit n_audio_submit "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_audio_stream_status n_audio_stream_status "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_audio_flush n_audio_flush "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_audio_close n_audio_close "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_audio_outputs n_audio_outputs "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_audio_inputs n_audio_inputs "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_audio_port_list_count n_audio_port_list_count "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_audio_port_list_item n_audio_port_list_item "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_audio_port_list_release n_audio_port_list_release "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_audio_output_name n_audio_output_name "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_audio_input_name n_audio_input_name "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_audio_watch n_audio_watch "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_audio_watch_take n_audio_watch_take "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_audio_capture_open n_audio_capture_open "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_audio_capture_start n_audio_capture_start "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_audio_capture_stop n_audio_capture_stop "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_audio_capture_read n_audio_capture_read "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_audio_capture_status n_audio_capture_status "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_audio_capture_close n_audio_capture_close "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_audio_permits n_audio_permits "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_audio_permit n_audio_permit "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_audio_permits_encode n_audio_permits_encode "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_audio_permits_decode n_audio_permits_decode "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_channel_pair n_channel_pair "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_channel_send n_channel_send "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_channel_receive n_channel_receive "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_channel_receive_from n_channel_receive_from "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_channel_wait n_channel_wait "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_channel_peer n_channel_peer "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_identity_self n_identity_self "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_program_identity n_program_identity "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_service_connect n_service_connect "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_service_listen n_service_listen "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_inlet_connect n_inlet_connect "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_inlet_accept n_inlet_accept "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_device_ledger_create n_device_ledger_create "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_device_ledger_update n_device_ledger_update "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_device_ledger_generation n_device_ledger_generation "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_device_ledger_count n_device_ledger_count "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_device_ledger_item n_device_ledger_item "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_device_ledger_find n_device_ledger_find "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_device_ledger_number n_device_ledger_number "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_device_ledger_connections n_device_ledger_connections "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_device_ledger_free n_device_ledger_free "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_device_open n_device_open "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_device_request n_device_request "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_device_map n_device_map "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_resolve n_net_resolve "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_dns_lookup_start n_dns_lookup_start "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_dns_lookup_channel n_dns_lookup_channel "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_dns_lookup_take n_dns_lookup_take "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_dns_lookup_free n_dns_lookup_free "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_proxy_for n_net_proxy_for "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_network_links_read n_network_links_read "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_network_links_count n_network_links_count "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_network_links_item n_network_links_item "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_network_links_free n_network_links_free "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_document_open n_document_open "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_document_read_at n_document_read_at "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_document_write_at n_document_write_at "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_document_size n_document_size "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_document_info n_document_info "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_document_set_size n_document_set_size "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_document_set_modified n_document_set_modified "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_document_claim n_document_claim "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_document_release n_document_release "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_document_memory n_document_memory "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_document_map n_document_map "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_document_commit n_document_commit "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_document_save n_document_save "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_document_append n_document_append "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_document_load n_document_load "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_entry_info n_entry_info "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_store_space n_store_space "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_entry_remove n_entry_remove "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_entry_set_modified n_entry_set_modified "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_entry_move n_entry_move "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_entry_replace n_entry_replace "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_entry_watch n_entry_watch "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_folder_create n_folder_create "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_folder_list n_folder_list "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_events_create n_events_create "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_events_watch n_events_watch "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_events_watch_address n_events_watch_address "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_events_timer n_events_timer "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_events_unwatch n_events_unwatch "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_events_wait n_events_wait "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_watch_take n_watch_take "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_gpu_list n_gpu_list "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_gpu_fence_create n_gpu_fence_create "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_gpu_fence_create_with_failure n_gpu_fence_create_with_failure "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_gpu_fence_wait n_gpu_fence_wait "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_gpu_fence_point n_gpu_fence_point "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_gpu_buffer_info n_gpu_buffer_info "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_vulkan_surface_create n_vulkan_surface_create "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_image_load n_image_load "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_image_load_dependency n_image_load_dependency "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_extension_load n_extension_load "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_image_failure n_image_failure "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_binding_table_create n_binding_table_create "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_image_users n_image_users "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_image_symbol n_image_symbol "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_image_for_address n_image_for_address "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_image_for_provider n_image_for_provider "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_image_range n_image_range "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_image_prepare n_image_prepare "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_image_release n_image_release "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_process_built n_process_built "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_provider_minor n_provider_minor "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_input_devices n_input_devices "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_input_device_list_count n_input_device_list_count "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_input_device_list_item n_input_device_list_item "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_input_device_list_find n_input_device_list_find "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_input_device_list_release n_input_device_list_release "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_locale_now n_locale_now "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_language_now n_language_now "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_language_subtag n_language_subtag "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_locale_generation n_locale_generation "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_language_watch n_language_watch "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_locale_date n_locale_date "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_locale_time n_locale_time "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_locale_day n_locale_day "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_locale_long_date n_locale_long_date "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_locale_number n_locale_number "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_locale_languages n_locale_languages "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_locale_result n_locale_result "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_locale_link_failure n_locale_link_failure "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_locale_weekday n_locale_weekday "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_locale_month n_locale_month "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_machine_info n_machine_info "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_cpu_info n_cpu_info "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_random n_random "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_memory_reserve n_memory_reserve "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_memory_commit n_memory_commit "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_memory_decommit n_memory_decommit "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_memory_protect n_memory_protect "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_memory_written n_memory_written "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_memory_release n_memory_release "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_memory_address_end n_memory_address_end "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_heap_usage n_heap_usage "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_code_create n_code_create "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_code_allowed n_code_allowed "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_code_install n_code_install "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_code_remove n_code_remove "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_code_place n_code_place "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_shared_create n_shared_create "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_shared_reserve n_shared_reserve "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_shared_map n_shared_map "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_ip_parse n_net_ip_parse "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_ip_format n_net_ip_format "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_endpoint_parse n_net_endpoint_parse "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_endpoint_format n_net_endpoint_format "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_host_literal n_net_host_literal "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_ip_equal n_net_ip_equal "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_ip_is_unspecified n_net_ip_is_unspecified "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_ip_is_loopback n_net_ip_is_loopback "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_ip_is_multicast n_net_ip_is_multicast "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_ip_is_link_local n_net_ip_is_link_local "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_sort_destinations n_net_sort_destinations "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_adapters n_net_adapters "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_adapter_stats n_net_adapter_stats "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_addresses n_net_addresses "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_routes n_net_routes "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_neighbors n_net_neighbors "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_dns_servers n_net_dns_servers "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_watch n_net_watch "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_source n_net_source "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_wait_up n_net_wait_up "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_wait n_net_wait "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_endpoints n_net_endpoints "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_udp_open n_udp_open "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_udp_group_open n_udp_group_open "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_udp_group_add n_udp_group_add "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_udp_send n_udp_send "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_udp_receive n_udp_receive "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_udp_receive_until n_udp_receive_until "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_udp_join n_udp_join "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_tcp_connect n_tcp_connect "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_tcp_connect_until n_tcp_connect_until "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_tcp_result n_tcp_result "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_tcp_listen n_tcp_listen "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_tcp_accept n_tcp_accept "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_tcp_accept_until n_tcp_accept_until "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_tcp_send n_tcp_send "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_tcp_send_until n_tcp_send_until "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_tcp_receive n_tcp_receive "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_tcp_receive_until n_tcp_receive_until "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_tcp_finish n_tcp_finish "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_tcp_abort n_tcp_abort "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_tcp_get_status n_tcp_get_status "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_tcp_configure n_tcp_configure "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_echo_open n_echo_open "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_echo_send n_echo_send "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_echo_receive n_echo_receive "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_ping n_net_ping "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_ring_map n_net_ring_map "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_ring_unmap n_net_ring_unmap "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_tcp_ring_consumed n_tcp_ring_consumed "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_udp_ring_consumed n_udp_ring_consumed "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_udp_ring_read n_udp_ring_read "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_net_connect n_net_connect "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_packages_answer_head n_packages_answer_head "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_packages_answer_record n_packages_answer_record "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_packages_answer_release n_packages_answer_release "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_packages_inspect n_packages_inspect "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_packages_list n_packages_list "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_packages_generations n_packages_generations "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_packages_stale n_packages_stale "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_packages_repair n_packages_repair "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_packages_remove n_packages_remove "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_packages_switch n_packages_switch "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_packages_install n_packages_install "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_packages_watch n_packages_watch "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_packages_call_channel n_packages_call_channel "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_packages_call_take n_packages_call_take "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_packages_call_cancel n_packages_call_cancel "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_packages_call_close n_packages_call_close "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_parallel_profile_enable n_parallel_profile_enable "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_parallel_stage_stats n_parallel_stage_stats "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_parallel_stage_name n_parallel_stage_name "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_parallel_record_work n_parallel_record_work "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_parallel_active n_parallel_active "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_parallel_worker_index n_parallel_worker_index "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_parallel_jobs n_parallel_jobs "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_parallel_enable n_parallel_enable "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_parallel_shutdown n_parallel_shutdown "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_path_is_complete n_path_is_complete "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_path_join n_path_join "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_path_complete n_path_complete "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_path_name n_path_name "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_path_from_url n_path_from_url "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_path_to_url n_path_to_url "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_folder n_folder "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_folder_set n_folder_set "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_user_folder n_user_folder "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_temp_folder n_temp_folder "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_certificates_folder n_certificates_folder "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_app_data_folder n_app_data_folder "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_program_path n_program_path "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_programs_list n_programs_list "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_program_by_number n_program_by_number "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_program_list_count n_program_list_count "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_program_list_item n_program_list_item "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_program_list_release n_program_list_release "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_program_run n_program_run "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_program_open_document n_program_open_document "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_program_claims n_program_claims "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_program_claim_list_count n_program_claim_list_count "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_program_claim_list_item n_program_claim_list_item "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_program_claim_list_release n_program_claim_list_release "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_program_commands n_program_commands "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_program_command_list_count n_program_command_list_count "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_program_command_list_item n_program_command_list_item "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_program_command_list_release n_program_command_list_release "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_program_place n_program_place "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_program_choose n_program_choose "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_document_ask n_document_ask "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_document_choice_count n_document_choice_count "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_document_choice_item n_document_choice_item "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_document_choice_release n_document_choice_release "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_service_ready n_service_ready "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_service_session n_service_session "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_services_list n_services_list "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_service_list_count n_service_list_count "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_service_list_item n_service_list_item "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_service_list_end n_service_list_end "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_service_list_release n_service_list_release "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_services_control n_services_control "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_session_end n_session_end "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_machine_power n_machine_power "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_machine_choose n_machine_choose "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_machine_screen n_machine_screen "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_screen_picture_size n_screen_picture_size "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_screen_picture_pixels n_screen_picture_pixels "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_screen_picture_release n_screen_picture_release "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_device n_setting_device "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_get n_setting_get "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_get_int n_setting_get_int "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_set n_setting_set "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_set_int n_setting_set_int "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_set_if n_setting_set_if "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_try n_setting_try "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_preview n_setting_preview "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_commit n_setting_commit "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_revert n_setting_revert "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_watch_open n_setting_watch_open "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_watch_channel n_setting_watch_channel "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_watch_changes n_setting_watch_changes "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_watch_take n_setting_watch_take "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_watch_close n_setting_watch_close "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_list n_setting_list "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_declare n_setting_declare "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_owner_open n_setting_owner_open "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_owner_declare n_setting_owner_declare "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_owner_take n_setting_owner_take "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_owner_answer n_setting_owner_answer "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_session n_setting_session "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_machine_name n_machine_name "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_effective n_setting_effective "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_describe n_setting_describe "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_setting_effective_watch n_setting_effective_watch "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_sound_effect n_sound_effect "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_wav_open n_wav_open "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_wav_close n_wav_close "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_wav_info n_wav_info "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_wav_seek n_wav_seek "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_wav_read n_wav_read "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_wav_ms n_wav_ms "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_terminal n_terminal "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_terminal_size n_terminal_size "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_interrupts n_interrupts "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_interrupts_take n_interrupts_take "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_interrupts_claim n_interrupts_claim "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_interrupts_release n_interrupts_release "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_console_receive n_console_receive "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_key_vt_bytes n_key_vt_bytes "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_key_translate n_key_translate "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_line_read n_line_read "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_line_history n_line_history "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_thread_join n_thread_join "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_thread_detach n_thread_detach "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_thread_exit n_thread_exit "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_thread_id n_thread_id "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_thread_name n_thread_name "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_thread_schedule n_thread_schedule "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_thread_schedule_deadline n_thread_schedule_deadline "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_thread_stats n_thread_stats "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_thread_stack_bounds n_thread_stack_bounds "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_wait_on_address n_wait_on_address "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_wait_on_address64 n_wait_on_address64 "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_wake_address n_wake_address "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_yield n_yield "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_sleep_until n_sleep_until "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_cpu_index n_cpu_index "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_cpu_spin_hint n_cpu_spin_hint "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_cpu_fence_all n_cpu_fence_all "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_cpu_fence_reads n_cpu_fence_reads "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_cpu_fence_writes n_cpu_fence_writes "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_tls_module_create n_tls_module_create "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_tls_module_release n_tls_module_release "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_clock_monotonic n_clock_monotonic "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_clock_boot n_clock_boot "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_clock_wall n_clock_wall "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_clock_tsc_hz n_clock_tsc_hz "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_clock_after n_clock_after "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_clock_machine_offset n_clock_machine_offset "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_clock_watch n_clock_watch "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_time_zone_user n_time_zone_user "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_time_zone_find n_time_zone_find "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_time_zone_name_at n_time_zone_name_at "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_time_zone_name n_time_zone_name "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_time_zone_offset n_time_zone_offset "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_time_zone_instants n_time_zone_instants "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_time_zone_transition_after n_time_zone_transition_after "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_time_zone_listed n_time_zone_listed "nocturne.core"
//go:cgo_import_dynamic internal/nocturne/core._n_time_zone_countries n_time_zone_countries "nocturne.core"

// インポートのスロット（読み込みが番地を書く。弱いインポートは、提供者に無ければ 0）。
var (
	_n_result_text,
	_n_handle_close,
	_n_handle_kind,
	_n_handle_duplicate,
	_n_accounts_call,
	_n_accounts_list,
	_n_app_launch,
	_n_launch_terminal,
	_n_app_result,
	_n_app_end_text,
	_n_app_end_success,
	_n_app_abort,
	_n_app_stop,
	_n_app_self,
	_n_app_parent,
	_n_app_open,
	_n_app_id,
	_n_app_has_ended,
	_n_app_info,
	_n_app_stats,
	_n_app_children,
	_n_thread_state,
	_n_app_cpu_ns,
	_n_app_memory,
	_n_system_log_open,
	_n_argument_count,
	_n_argument,
	_n_environment_count,
	_n_environment,
	_n_input,
	_n_output,
	_n_log,
	_n_run_wait,
	_n_find_program,
	_n_generation_open,
	_n_generation_watch,
	_n_audio_open,
	_n_audio_submit,
	_n_audio_stream_status,
	_n_audio_flush,
	_n_audio_close,
	_n_audio_outputs,
	_n_audio_inputs,
	_n_audio_port_list_count,
	_n_audio_port_list_item,
	_n_audio_port_list_release,
	_n_audio_output_name,
	_n_audio_input_name,
	_n_audio_watch,
	_n_audio_watch_take,
	_n_audio_capture_open,
	_n_audio_capture_start,
	_n_audio_capture_stop,
	_n_audio_capture_read,
	_n_audio_capture_status,
	_n_audio_capture_close,
	_n_audio_permits,
	_n_audio_permit,
	_n_audio_permits_encode,
	_n_audio_permits_decode,
	_n_channel_pair,
	_n_channel_send,
	_n_channel_receive,
	_n_channel_receive_from,
	_n_channel_wait,
	_n_channel_peer,
	_n_identity_self,
	_n_program_identity,
	_n_service_connect,
	_n_service_listen,
	_n_inlet_connect,
	_n_inlet_accept,
	_n_device_ledger_create,
	_n_device_ledger_update,
	_n_device_ledger_generation,
	_n_device_ledger_count,
	_n_device_ledger_item,
	_n_device_ledger_find,
	_n_device_ledger_number,
	_n_device_ledger_connections,
	_n_device_ledger_free,
	_n_device_open,
	_n_device_request,
	_n_device_map,
	_n_net_resolve,
	_n_dns_lookup_start,
	_n_dns_lookup_channel,
	_n_dns_lookup_take,
	_n_dns_lookup_free,
	_n_net_proxy_for,
	_n_network_links_read,
	_n_network_links_count,
	_n_network_links_item,
	_n_network_links_free,
	_n_document_open,
	_n_document_read_at,
	_n_document_write_at,
	_n_document_size,
	_n_document_info,
	_n_document_set_size,
	_n_document_set_modified,
	_n_document_claim,
	_n_document_release,
	_n_document_memory,
	_n_document_map,
	_n_document_commit,
	_n_document_save,
	_n_document_append,
	_n_document_load,
	_n_entry_info,
	_n_store_space,
	_n_entry_remove,
	_n_entry_set_modified,
	_n_entry_move,
	_n_entry_replace,
	_n_entry_watch,
	_n_folder_create,
	_n_folder_list,
	_n_events_create,
	_n_events_watch,
	_n_events_watch_address,
	_n_events_timer,
	_n_events_unwatch,
	_n_events_wait,
	_n_watch_take,
	_n_gpu_list,
	_n_gpu_fence_create,
	_n_gpu_fence_create_with_failure,
	_n_gpu_fence_wait,
	_n_gpu_fence_point,
	_n_gpu_buffer_info,
	_n_vulkan_surface_create,
	_n_image_load,
	_n_image_load_dependency,
	_n_extension_load,
	_n_image_failure,
	_n_binding_table_create,
	_n_image_users,
	_n_image_symbol,
	_n_image_for_address,
	_n_image_for_provider,
	_n_image_range,
	_n_image_prepare,
	_n_image_release,
	_n_process_built,
	_n_provider_minor,
	_n_input_devices,
	_n_input_device_list_count,
	_n_input_device_list_item,
	_n_input_device_list_find,
	_n_input_device_list_release,
	_n_locale_now,
	_n_language_now,
	_n_language_subtag,
	_n_locale_generation,
	_n_language_watch,
	_n_locale_date,
	_n_locale_time,
	_n_locale_day,
	_n_locale_long_date,
	_n_locale_number,
	_n_locale_languages,
	_n_locale_result,
	_n_locale_link_failure,
	_n_locale_weekday,
	_n_locale_month,
	_n_machine_info,
	_n_cpu_info,
	_n_random,
	_n_memory_reserve,
	_n_memory_commit,
	_n_memory_decommit,
	_n_memory_protect,
	_n_memory_written,
	_n_memory_release,
	_n_memory_address_end,
	_n_heap_usage,
	_n_code_create,
	_n_code_allowed,
	_n_code_install,
	_n_code_remove,
	_n_code_place,
	_n_shared_create,
	_n_shared_reserve,
	_n_shared_map,
	_n_net_ip_parse,
	_n_net_ip_format,
	_n_net_endpoint_parse,
	_n_net_endpoint_format,
	_n_net_host_literal,
	_n_net_ip_equal,
	_n_net_ip_is_unspecified,
	_n_net_ip_is_loopback,
	_n_net_ip_is_multicast,
	_n_net_ip_is_link_local,
	_n_net_sort_destinations,
	_n_net_adapters,
	_n_net_adapter_stats,
	_n_net_addresses,
	_n_net_routes,
	_n_net_neighbors,
	_n_net_dns_servers,
	_n_net_watch,
	_n_net_source,
	_n_net_wait_up,
	_n_net_wait,
	_n_net_endpoints,
	_n_udp_open,
	_n_udp_group_open,
	_n_udp_group_add,
	_n_udp_send,
	_n_udp_receive,
	_n_udp_receive_until,
	_n_udp_join,
	_n_tcp_connect,
	_n_tcp_connect_until,
	_n_tcp_result,
	_n_tcp_listen,
	_n_tcp_accept,
	_n_tcp_accept_until,
	_n_tcp_send,
	_n_tcp_send_until,
	_n_tcp_receive,
	_n_tcp_receive_until,
	_n_tcp_finish,
	_n_tcp_abort,
	_n_tcp_get_status,
	_n_tcp_configure,
	_n_echo_open,
	_n_echo_send,
	_n_echo_receive,
	_n_net_ping,
	_n_net_ring_map,
	_n_net_ring_unmap,
	_n_tcp_ring_consumed,
	_n_udp_ring_consumed,
	_n_udp_ring_read,
	_n_net_connect,
	_n_packages_answer_head,
	_n_packages_answer_record,
	_n_packages_answer_release,
	_n_packages_inspect,
	_n_packages_list,
	_n_packages_generations,
	_n_packages_stale,
	_n_packages_repair,
	_n_packages_remove,
	_n_packages_switch,
	_n_packages_install,
	_n_packages_watch,
	_n_packages_call_channel,
	_n_packages_call_take,
	_n_packages_call_cancel,
	_n_packages_call_close,
	_n_parallel_profile_enable,
	_n_parallel_stage_stats,
	_n_parallel_stage_name,
	_n_parallel_record_work,
	_n_parallel_active,
	_n_parallel_worker_index,
	_n_parallel_jobs,
	_n_parallel_enable,
	_n_parallel_shutdown,
	_n_path_is_complete,
	_n_path_join,
	_n_path_complete,
	_n_path_name,
	_n_path_from_url,
	_n_path_to_url,
	_n_folder,
	_n_folder_set,
	_n_user_folder,
	_n_temp_folder,
	_n_certificates_folder,
	_n_app_data_folder,
	_n_program_path,
	_n_programs_list,
	_n_program_by_number,
	_n_program_list_count,
	_n_program_list_item,
	_n_program_list_release,
	_n_program_run,
	_n_program_open_document,
	_n_program_claims,
	_n_program_claim_list_count,
	_n_program_claim_list_item,
	_n_program_claim_list_release,
	_n_program_commands,
	_n_program_command_list_count,
	_n_program_command_list_item,
	_n_program_command_list_release,
	_n_program_place,
	_n_program_choose,
	_n_document_ask,
	_n_document_choice_count,
	_n_document_choice_item,
	_n_document_choice_release,
	_n_service_ready,
	_n_service_session,
	_n_services_list,
	_n_service_list_count,
	_n_service_list_item,
	_n_service_list_end,
	_n_service_list_release,
	_n_services_control,
	_n_session_end,
	_n_machine_power,
	_n_machine_choose,
	_n_machine_screen,
	_n_screen_picture_size,
	_n_screen_picture_pixels,
	_n_screen_picture_release,
	_n_setting_device,
	_n_setting_get,
	_n_setting_get_int,
	_n_setting_set,
	_n_setting_set_int,
	_n_setting_set_if,
	_n_setting_try,
	_n_setting_preview,
	_n_setting_commit,
	_n_setting_revert,
	_n_setting_watch_open,
	_n_setting_watch_channel,
	_n_setting_watch_changes,
	_n_setting_watch_take,
	_n_setting_watch_close,
	_n_setting_list,
	_n_setting_declare,
	_n_setting_owner_open,
	_n_setting_owner_declare,
	_n_setting_owner_take,
	_n_setting_owner_answer,
	_n_setting_session,
	_n_machine_name,
	_n_setting_effective,
	_n_setting_describe,
	_n_setting_effective_watch,
	_n_sound_effect,
	_n_wav_open,
	_n_wav_close,
	_n_wav_info,
	_n_wav_seek,
	_n_wav_read,
	_n_wav_ms,
	_n_terminal,
	_n_terminal_size,
	_n_interrupts,
	_n_interrupts_take,
	_n_interrupts_claim,
	_n_interrupts_release,
	_n_console_receive,
	_n_key_vt_bytes,
	_n_key_translate,
	_n_line_read,
	_n_line_history,
	_n_thread_join,
	_n_thread_detach,
	_n_thread_exit,
	_n_thread_id,
	_n_thread_name,
	_n_thread_schedule,
	_n_thread_schedule_deadline,
	_n_thread_stats,
	_n_thread_stack_bounds,
	_n_wait_on_address,
	_n_wait_on_address64,
	_n_wake_address,
	_n_yield,
	_n_sleep_until,
	_n_cpu_index,
	_n_cpu_spin_hint,
	_n_cpu_fence_all,
	_n_cpu_fence_reads,
	_n_cpu_fence_writes,
	_n_tls_module_create,
	_n_tls_module_release,
	_n_clock_monotonic,
	_n_clock_boot,
	_n_clock_wall,
	_n_clock_tsc_hz,
	_n_clock_after,
	_n_clock_machine_offset,
	_n_clock_watch,
	_n_time_zone_user,
	_n_time_zone_find,
	_n_time_zone_name_at,
	_n_time_zone_name,
	_n_time_zone_offset,
	_n_time_zone_instants,
	_n_time_zone_transition_after,
	_n_time_zone_listed,
	_n_time_zone_countries uintptr
)

// Handle は種類を問わないハンドル。
type Handle int32

// 終わりの無い締め切り（単調時計の ns の最大）。
const ClockNever uint64 = 18446744073709551615

// 名前（パスの一つの区切り）の byte の数の上限。
const NameMax uint32 = 255

// ハンドルがイベントキューに知らせる出来事（n_events_watch の interest、通知の events）。ハンドルの種類ごとの
// イベントの値は、この旗の値と同じ。
type Event uint32

const (
	// メッセージ、入力、接続、データが待っている。
	EventReceivable Event = 1 << 0
	// 送れる。
	EventSendable Event = 1 << 1
	// 相手の端が閉じた。
	EventClosed Event = 1 << 2
	// アプリが終わった。
	EventAppEnded Event = 1 << 3
	// タイマーが来た。
	EventTimer Event = 1 << 4
	// 見張っている記憶の語に知らせがあった。
	EventAddress Event = 1 << 5
	// n_document_commit で始めた保存の結果が出た。
	EventSaved Event = 1 << 6
)

// 開いた文書。
type Document int32

const (
	DocumentSaved uint32 = 64
)

// メッセージのチャネルの端。
type Channel int32

const (
	ChannelReceivable uint32 = 1
	ChannelSendable uint32 = 2
	ChannelClosed uint32 = 4
)

// 共有のページ。
type Shared int32

// アプリ（起動したもの、開いたもの）。
type App int32

const (
	AppEnded uint32 = 8
)

// イベントキュー。
type Events int32

const (
	EventsReceivable uint32 = 1
)

// 見張り：見張っているものが変わると受け取れる。
type Watch int32

const (
	WatchReceivable uint32 = 1
	WatchClosed uint32 = 4
)

// コードの領域。
type Code int32

// 結び付けの表。
type Binding int32

// 特権を一つ持つ能力。持つことが権限の証明で、起動の引き渡しで子へ渡す。
type Capability int32

// ハンドルの種類（n_handle_kind）。
type Kind uint32

const (
	KindDocument Kind = 1
	KindFolder Kind = 2
	KindChannel Kind = 3
	KindShared Kind = 5
	KindApp Kind = 6
	KindEvents Kind = 7
	KindDevice Kind = 8
	KindTcp Kind = 9
	KindWatch Kind = 13
	KindCapability Kind = 14
	KindConsole Kind = 15
	KindUdp Kind = 16
	KindEcho Kind = 17
	KindGpuFence Kind = 25
	KindGpuPoint Kind = 26
	KindGpuBuffer Kind = 27
	KindCode Kind = 29
	KindBinding Kind = 33
)

// 記憶の番地の範囲。
type Range struct {
	Address uint64
	Bytes uint64
}

var _ = [1]struct{}{}[unsafe.Sizeof(Range{})-16]
var _ = [1]struct{}{}[unsafe.Offsetof(Range{}.Bytes)-8]

// イベントキューの通知：見張りの token と、起きた出来事と、その時刻（単調時計の ns）。時刻はタイマーなら格子の上の
// 予定の時刻、ほかはカーネルが変化を知った時刻で、待ちの遅れと周期のずれを時計を読み直さずに測れる。
type Notification struct {
	Token uint64
	Events Event
	Reserved uint32
	Time uint64
}

var _ = [1]struct{}{}[unsafe.Sizeof(Notification{})-24]
var _ = [1]struct{}{}[unsafe.Offsetof(Notification{}.Events)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(Notification{}.Reserved)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(Notification{}.Time)-16]

// 合言葉の byte の数の上限。
const AccountPasswordMax uint32 = 255

// 利用者の級。
type AccountClass uint32

const (
	AccountClassUser AccountClass = 0
	AccountClassAdmin AccountClass = 1
)

// 要求の種類。
type AccountsOp uint32

const (
	// 全部の利用者（accounts_list を使う）。
	AccountsOpList AccountsOp = 1
	// 相手自身。システムの身元は not_found。
	AccountsOpSelf AccountsOp = 2
	// 利用者を作る。一人目は誰が頼んでも admin になり、二人目からは管理者の級以上。
	AccountsOpCreate AccountsOp = 3
	// name と password が合えば、その利用者（システムの級）。
	AccountsOpVerify AccountsOp = 4
	// user の級を account_class にする（管理者の級以上。最後の admin は下げられない）。
	AccountsOpSetClass AccountsOp = 5
	// user のフォルダーと一時フォルダーを用意する（システムの級）。
	AccountsOpPrepare AccountsOp = 6
)

// 一人の利用者。
type Account struct {
	// 1 から。
	User uint32
	AccountClass AccountClass
	// 起動の時に合言葉なしで入る。
	AutoLogin uint32
	HasPassword uint32
	Name [64]byte
	// "C:\Users\" と名前。
	Folder [96]byte
}

var _ = [1]struct{}{}[unsafe.Sizeof(Account{})-176]
var _ = [1]struct{}{}[unsafe.Offsetof(Account{}.AccountClass)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(Account{}.AutoLogin)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(Account{}.HasPassword)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(Account{}.Name)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(Account{}.Folder)-80]

type AccountsRequest struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Op AccountsOp
	User uint32
	AccountClass AccountClass
	AutoLogin uint32
	Name [64]byte
	Password [256]byte
}

// AccountsRequest の最初の版の大きさ。
const AccountsRequestFirstBytes = 344

var _ = [1]struct{}{}[unsafe.Sizeof(AccountsRequest{})-344]
var _ = [1]struct{}{}[unsafe.Offsetof(AccountsRequest{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(AccountsRequest{}.Op)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(AccountsRequest{}.User)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(AccountsRequest{}.AccountClass)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(AccountsRequest{}.AutoLogin)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(AccountsRequest{}.Name)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(AccountsRequest{}.Password)-88]

type AccountsReply struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Count uint32
	ReservedTail uint32
	Account Account
}

// AccountsReply の最初の版の大きさ。
const AccountsReplyFirstBytes = 192

var _ = [1]struct{}{}[unsafe.Sizeof(AccountsReply{})-192]
var _ = [1]struct{}{}[unsafe.Offsetof(AccountsReply{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(AccountsReply{}.Count)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(AccountsReply{}.ReservedTail)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(AccountsReply{}.Account)-16]

// 流れの組：入力、出力、記録。
type Stream uint32

const (
	StreamInput Stream = 1 << 0
	StreamOutput Stream = 1 << 1
	StreamLog Stream = 1 << 2
)

// 起動の選び。
type LaunchOptions uint32

const (
	// 子は親のプログラムの番号を継ぐ（同じアプリの別のプロセス）。
	LaunchOptionsSameProgram LaunchOptions = 1 << 0
	// 登録されていないプログラムを launch の table で起動する。
	LaunchOptionsTable LaunchOptions = 1 << 1
	// 子の身元を launch の identity にする。
	LaunchOptionsIdentity LaunchOptions = 1 << 2
	// 起動元が実行できる記憶を新しく作る権利を持てば、それも handles の後ろに足して子へ渡す（組んだプログラムを走らせる
	// 道具：cargo run、ビルドスクリプト、コンパイラーの子。run_wait はいつも渡す）。持たなければ何も足さない。
	LaunchOptionsExecute LaunchOptions = 1 << 3
)

// 子の身元：user と session を親と変えるには identity_grant に身元を与える能力を渡す。class は親を越えられない。
type LaunchIdentity struct {
	User uint32
	Session uint32
	Class Class
	Reserved uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(LaunchIdentity{})-16]
var _ = [1]struct{}{}[unsafe.Offsetof(LaunchIdentity{}.Session)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(LaunchIdentity{}.Class)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(LaunchIdentity{}.Reserved)-12]

// 起動が子へ渡せる文の byte の数の上限：プログラムのパス、今のフォルダー、引数と環境の項（どれも後ろの 0 の byte を
// 含む）に、引数と環境の項ごとと二つの並びの終わりに 8 byte ずつを足した数。越えれば too_many_arguments。
const LaunchMaxBytes uint64 = 4194304

// 起動の求め。
type Launch struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 引数：各引数の後ろに 0 の byte を置いて並べた文。最初の引数はプログラムの名前。
	Arguments unsafe.Pointer
	ArgumentsBytes uint64
	// 環境："NAME=value" の後ろに 0 の byte を置いて並べた文。
	Environment unsafe.Pointer
	EnvironmentBytes uint64
	// 子へ渡すハンドル（能力と受け口）。負の項は空きとして渡す。
	Handles unsafe.Pointer
	HandlesCount uint64
	// 子の今のフォルダー。空なら起動元の今のフォルダー。
	Folder unsafe.Pointer
	FolderBytes uint64
	// 子の入力、出力、記録の流れ。負なら渡さない。
	Input Handle
	Output Handle
	Log Handle
	// Ctrl+C の知らせを受けるチャネル。負なら無し。
	Interrupts Handle
	// 身元を与える能力（options の identity で user か session を変える時）。負なら無し。
	IdentityGrant Handle
	// 結び付けの表（options の table の時）。
	Table Handle
	// 渡す流れのうち端末へつながるもの（launch_terminal）。
	Terminal Stream
	Options LaunchOptions
	Identity LaunchIdentity
	// 子に分ける固定できる量（image_prepare が固定できる記憶。byte、頁に切り下げる）。起動元の残りから引き、子と、子が
	// 分けた先が全部終われば起動元へ戻る。0 なら子は固定できない。
	Pinnable uint64
}

// SetArguments は arguments に v を置く。s は v より長く生きない。
func (s *Launch) SetArguments(v string) {
	s.Arguments = unsafe.Pointer(unsafe.StringData(v))
	s.ArgumentsBytes = uint64(len(v))
}

// ArgumentsString は arguments を写した文字列。
func (s *Launch) ArgumentsString() string {
	return string(unsafe.Slice((*byte)(s.Arguments), s.ArgumentsBytes))
}

// SetEnvironment は environment に v を置く。s は v より長く生きない。
func (s *Launch) SetEnvironment(v string) {
	s.Environment = unsafe.Pointer(unsafe.StringData(v))
	s.EnvironmentBytes = uint64(len(v))
}

// EnvironmentString は environment を写した文字列。
func (s *Launch) EnvironmentString() string {
	return string(unsafe.Slice((*byte)(s.Environment), s.EnvironmentBytes))
}

// SetHandles は handles に v を置く。s は v より長く生きない。
func (s *Launch) SetHandles(v []Handle) {
	s.Handles = unsafe.Pointer(unsafe.SliceData(v))
	s.HandlesCount = uint64(len(v))
}

// HandlesSlice は handles の指すメモリ（写さない）。
func (s *Launch) HandlesSlice() []Handle {
	return unsafe.Slice((*Handle)(s.Handles), s.HandlesCount)
}

// SetFolder は folder に v を置く。s は v より長く生きない。
func (s *Launch) SetFolder(v string) {
	s.Folder = unsafe.Pointer(unsafe.StringData(v))
	s.FolderBytes = uint64(len(v))
}

// FolderString は folder を写した文字列。
func (s *Launch) FolderString() string {
	return string(unsafe.Slice((*byte)(s.Folder), s.FolderBytes))
}

// Launch の最初の版の大きさ。
const LaunchFirstBytes = 128

var _ = [1]struct{}{}[unsafe.Sizeof(Launch{})-128]
var _ = [1]struct{}{}[unsafe.Offsetof(Launch{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(Launch{}.Arguments)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(Launch{}.Environment)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(Launch{}.Handles)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(Launch{}.Folder)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(Launch{}.Input)-72]
var _ = [1]struct{}{}[unsafe.Offsetof(Launch{}.Output)-76]
var _ = [1]struct{}{}[unsafe.Offsetof(Launch{}.Log)-80]
var _ = [1]struct{}{}[unsafe.Offsetof(Launch{}.Interrupts)-84]
var _ = [1]struct{}{}[unsafe.Offsetof(Launch{}.IdentityGrant)-88]
var _ = [1]struct{}{}[unsafe.Offsetof(Launch{}.Table)-92]
var _ = [1]struct{}{}[unsafe.Offsetof(Launch{}.Terminal)-96]
var _ = [1]struct{}{}[unsafe.Offsetof(Launch{}.Options)-100]
var _ = [1]struct{}{}[unsafe.Offsetof(Launch{}.Identity)-104]
var _ = [1]struct{}{}[unsafe.Offsetof(Launch{}.Pinnable)-120]

// アプリの終わり方の種類。
type AppEndKind uint32

const (
	// プログラムが自分で終わった。
	AppEndKindExited AppEndKind = 1
	// プログラムが先へ進めず、自分を失敗として打ち切った（app_abort）。
	AppEndKindAborted AppEndKind = 2
	// スレッドの一つで、カーネルが解かない CPU の例外が起きた。
	AppEndKindFault AppEndKind = 3
	// スレッドの一つが資源の上限を越えた。
	AppEndKindResource AppEndKind = 4
	// エントリーイメージの外の命令でカーネルへ入った。
	AppEndKindForeignCall AppEndKind = 5
	// 止められた。
	AppEndKindStopped AppEndKind = 6
)

// 終わりが起きた所。
type AppPlace struct {
	// スレッドの番号。
	Thread uint64
	// 命令の番地。
	Address uint64
	// その時に走っていた CPU の番号。
	Cpu uint32
	Reserved uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(AppPlace{})-24]
var _ = [1]struct{}{}[unsafe.Offsetof(AppPlace{}.Address)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(AppPlace{}.Cpu)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(AppPlace{}.Reserved)-20]

type AppExited struct {
	// プログラムが渡した code。0 が成功。
	Code int32
	Reserved uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(AppExited{})-8]
var _ = [1]struct{}{}[unsafe.Offsetof(AppExited{}.Reserved)-4]

type AppAborted struct {
	// 打ち切ったスレッド。
	Thread uint64
	// 打ち切りを呼んだ番地。プログラムが申告した値で、カーネルは確かめない。
	From uint64
}

var _ = [1]struct{}{}[unsafe.Sizeof(AppAborted{})-16]
var _ = [1]struct{}{}[unsafe.Offsetof(AppAborted{}.From)-8]

type AppFault struct {
	At AppPlace
	// 頁違反（vector 14）で触れた番地。ほかは 0。
	Address uint64
	// 例外の誤りの code。持たない例外は 0。
	Error uint64
	// 例外の番号（AMD64 APM Vol.2 の Table 8-1）。
	Vector uint32
	Reserved uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(AppFault{})-48]
var _ = [1]struct{}{}[unsafe.Offsetof(AppFault{}.Address)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(AppFault{}.Error)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(AppFault{}.Vector)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(AppFault{}.Reserved)-44]

// 越えた資源。
type AppResource uint32

const (
	// スレッドの stack を使い切った。
	AppResourceStack AppResource = 1
	// 頁の記憶が無かった。
	AppResourceMemory AppResource = 2
)

// memory の資源の、番地の空間の区間。
type AppRegion uint32

const (
	AppRegionUnknown AppRegion = 0
	// プログラムのイメージ。
	AppRegionImage AppRegion = 1
	AppRegionStack AppRegion = 2
	// 共有のマップ。
	AppRegionShared AppRegion = 3
	// 予約の区間の私的な頁。
	AppRegionReservation AppRegion = 4
)

type AppResourceEnd struct {
	At AppPlace
	// 触れた番地。
	Address uint64
	Resource AppResource
	Region AppRegion
}

var _ = [1]struct{}{}[unsafe.Sizeof(AppResourceEnd{})-40]
var _ = [1]struct{}{}[unsafe.Offsetof(AppResourceEnd{}.Address)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(AppResourceEnd{}.Resource)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(AppResourceEnd{}.Region)-36]

type AppForeignCall struct {
	// address はカーネルへ入った命令の次の番地。
	At AppPlace
	// 呼び出しの番号。
	Call uint64
}

var _ = [1]struct{}{}[unsafe.Sizeof(AppForeignCall{})-32]
var _ = [1]struct{}{}[unsafe.Offsetof(AppForeignCall{}.Call)-24]

// 止めたわけ。
type AppStopReason uint32

const (
	// アプリが app_stop で止めた。
	AppStopReasonAsked AppStopReason = 1
	// セッションの管理者がセッションを終えた。
	AppStopReasonSession AppStopReason = 2
	// システムが電源断か再起動の前に止めた。
	AppStopReasonPower AppStopReason = 3
)

type AppStopped struct {
	Reason AppStopReason
	Reserved uint32
	// 止めたアプリの識別子。システムなら 0。
	ByApp uint64
	// 止めたアプリの身元。システムなら 0 の欄。
	By Identity
	// asked で、止めるよう頼まれたアプリ（このアプリか、tree で頼まれたその上のアプリ）。ほかは 0。
	AskedApp uint64
	// 止めたアプリのプログラムの名前。
	ByProgram [32]byte
}

var _ = [1]struct{}{}[unsafe.Sizeof(AppStopped{})-80]
var _ = [1]struct{}{}[unsafe.Offsetof(AppStopped{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(AppStopped{}.ByApp)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(AppStopped{}.By)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(AppStopped{}.AskedApp)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(AppStopped{}.ByProgram)-48]

// アプリの終わり方。
type AppEnd struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Kind AppEndKind
	Reserved1 uint32
	How [128]byte
}

// HowExited は how を選択肢 exited として読み書きする。
func (s *AppEnd) HowExited() *AppExited {
	return (*AppExited)(unsafe.Pointer(&s.How[0]))
}

// HowAborted は how を選択肢 aborted として読み書きする。
func (s *AppEnd) HowAborted() *AppAborted {
	return (*AppAborted)(unsafe.Pointer(&s.How[0]))
}

// HowFault は how を選択肢 fault として読み書きする。
func (s *AppEnd) HowFault() *AppFault {
	return (*AppFault)(unsafe.Pointer(&s.How[0]))
}

// HowResource は how を選択肢 resource として読み書きする。
func (s *AppEnd) HowResource() *AppResourceEnd {
	return (*AppResourceEnd)(unsafe.Pointer(&s.How[0]))
}

// HowForeignCall は how を選択肢 foreign_call として読み書きする。
func (s *AppEnd) HowForeignCall() *AppForeignCall {
	return (*AppForeignCall)(unsafe.Pointer(&s.How[0]))
}

// HowStopped は how を選択肢 stopped として読み書きする。
func (s *AppEnd) HowStopped() *AppStopped {
	return (*AppStopped)(unsafe.Pointer(&s.How[0]))
}

// AppEnd の最初の版の大きさ。
const AppEndFirstBytes = 144

var _ = [1]struct{}{}[unsafe.Sizeof(AppEnd{})-144]
var _ = [1]struct{}{}[unsafe.Offsetof(AppEnd{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(AppEnd{}.Kind)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(AppEnd{}.Reserved1)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(AppEnd{}.How)-16]

// app_stop の選び。
type AppStopOptions uint32

const (
	// そのアプリが起動したアプリも全部止める。
	AppStopOptionsTree AppStopOptions = 1 << 0
)

// ハンドルのアプリの今。
type AppStatus struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 終わっていないスレッドの数。
	Threads uint32
	// そのうち、眠り、待ち、止める呼び出しの中にある数。
	Waiting uint32
	// 最初のスレッド（終わるとアプリが終わる）の今。
	MainState ThreadStatus
	Reserved1 uint32
	// 走らせているプログラムの名前（収まるだけ）。
	Program [32]byte
}

// AppStatus の最初の版の大きさ。
const AppStatusFirstBytes = 56

var _ = [1]struct{}{}[unsafe.Sizeof(AppStatus{})-56]
var _ = [1]struct{}{}[unsafe.Offsetof(AppStatus{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(AppStatus{}.Threads)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(AppStatus{}.Waiting)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(AppStatus{}.MainState)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(AppStatus{}.Reserved1)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(AppStatus{}.Program)-24]

// ハンドルのアプリの起動の段の時刻、ページフォールト、頁の数。
type AppUsage struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 段 s の時刻（単調時計の ns）は stage_ns[s - 1]。達していない段は 0。
	StageNs [5]uint64
	// ページフォールトの種類 k の回数は fault_kinds[k - 1]（全部のスレッドの累積）。
	FaultKinds [6]uint64
	// 作った私的なページ。
	FaultsMade uint64
	// マップした共有のページ。
	FaultsMapped uint64
	// 待ったページフォールト：pager の答えか、文書の読み込み。
	FaultsWaited uint64
	// ページフォールトにかかった時間の合計（ns）。
	FaultsNs uint64
	// 今の私的なページ（終わったアプリは 0）。
	PrivatePages uint64
	// 今マップしている共有のページ。
	SharedPages uint64
	// 最初の命令の前の私的なページ。
	FirstPrivatePages uint64
	// 最初の命令の前の共有のページ。
	FirstSharedPages uint64
}

// AppUsage の最初の版の大きさ。
const AppUsageFirstBytes = 160

var _ = [1]struct{}{}[unsafe.Sizeof(AppUsage{})-160]
var _ = [1]struct{}{}[unsafe.Offsetof(AppUsage{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(AppUsage{}.StageNs)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(AppUsage{}.FaultKinds)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(AppUsage{}.FaultsMade)-96]
var _ = [1]struct{}{}[unsafe.Offsetof(AppUsage{}.FaultsMapped)-104]
var _ = [1]struct{}{}[unsafe.Offsetof(AppUsage{}.FaultsWaited)-112]
var _ = [1]struct{}{}[unsafe.Offsetof(AppUsage{}.FaultsNs)-120]
var _ = [1]struct{}{}[unsafe.Offsetof(AppUsage{}.PrivatePages)-128]
var _ = [1]struct{}{}[unsafe.Offsetof(AppUsage{}.SharedPages)-136]
var _ = [1]struct{}{}[unsafe.Offsetof(AppUsage{}.FirstPrivatePages)-144]
var _ = [1]struct{}{}[unsafe.Offsetof(AppUsage{}.FirstSharedPages)-152]

// 標本の形。
type AudioSample uint16

const (
	// int16_t。
	AudioSampleS16 AudioSample = 0
	// int32_t。
	AudioSampleS32 AudioSample = 1
	// float、-1 から 1。
	AudioSampleF32 AudioSample = 2
)

// 流れの形式。channel の順は WAVE と同じ（左前、右前、中央、低音、左後、右後、左と右の中央寄り、後ろの中央、左横、右横と
// 続く）。出口と数が同じならそのまま出し、違えば左右に混ぜる。名前の無い位置の channel は混ぜない。
type AudioFormat struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 0 より大きい Hz。
	Rate uint32
	// 1 以上。
	Channels uint16
	Sample AudioSample
}

// AudioFormat の最初の版の大きさ。
const AudioFormatFirstBytes = 16

var _ = [1]struct{}{}[unsafe.Sizeof(AudioFormat{})-16]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioFormat{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioFormat{}.Rate)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioFormat{}.Channels)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioFormat{}.Sample)-14]

// 位置の数え方（audio_stream_state と audio_capture_state の clock）。
type AudioClock uint32

const (
	// 出口か入口の装置が言う位置。
	AudioClockDevice AudioClock = 1 << 0
	// 出口が無く、時計で数えた。
	AudioClockEstimated AudioClock = 1 << 1
	// 遠隔の相手の報告。
	AudioClockRemote AudioClock = 1 << 2
)

// 鳴らす流れの今。played_frames と played_at_ns は一組で、出口が位置を最後に報告した時の値。
type AudioStreamState struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// まだ混ぜていない frame。
	QueuedFrames uint32
	// 混ぜて出口へ渡し、まだ聞こえていない frame。
	DevicePendingFrames uint32
	// 聞こえ終えた frame の数（流れの始めか最後の audio_flush から）。
	PlayedFrames uint64
	// 書いた frame の数（played_frames と同じ始まりから）。
	CommittedFrames uint64
	// 出口の変更や電源の変化で音が途切れると増える。
	Generation uint32
	Clock AudioClock
	// 混ぜる時に音が足りなかった回数の累積。
	Underruns uint64
	// 足りなかった時間の累積（ns）。
	UnderrunNs uint64
	// played_frames を読んだ時の単調時計。
	PlayedAtNs uint64
	// 出口の時計の、単調時計に対する速さの差（10 億分の 1）。
	PacePpb int64
}

// AudioStreamState の最初の版の大きさ。
const AudioStreamStateFirstBytes = 72

var _ = [1]struct{}{}[unsafe.Sizeof(AudioStreamState{})-72]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioStreamState{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioStreamState{}.QueuedFrames)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioStreamState{}.DevicePendingFrames)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioStreamState{}.PlayedFrames)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioStreamState{}.CommittedFrames)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioStreamState{}.Generation)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioStreamState{}.Clock)-36]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioStreamState{}.Underruns)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioStreamState{}.UnderrunNs)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioStreamState{}.PlayedAtNs)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioStreamState{}.PacePpb)-64]

// 録る流れの今。
type AudioCaptureState struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 読める frame。輪に収まらず上書きされた分は数えない。
	AvailableFrames uint32
	// 入口の変更や電源の変化で音が途切れると増える。
	Generation uint32
	// 録った frame の数（流れの始めから）。
	CapturedFrames uint64
	// 読んだ frame の数。
	ReadFrames uint64
	// captured_frames の frame を入口から受けた時の単調時計。
	CapturedAtNs uint64
	// 読まれる前に上書きした frame の累積。
	Overruns uint64
	Clock AudioClock
	// 入口から音が来ている。
	Running uint32
	// 録る許しが取り消されて、流れは止まった。
	Revoked uint32
	Reserved1 uint32
}

// AudioCaptureState の最初の版の大きさ。
const AudioCaptureStateFirstBytes = 64

var _ = [1]struct{}{}[unsafe.Sizeof(AudioCaptureState{})-64]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioCaptureState{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioCaptureState{}.AvailableFrames)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioCaptureState{}.Generation)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioCaptureState{}.CapturedFrames)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioCaptureState{}.ReadFrames)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioCaptureState{}.CapturedAtNs)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioCaptureState{}.Overruns)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioCaptureState{}.Clock)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioCaptureState{}.Running)-52]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioCaptureState{}.Revoked)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioCaptureState{}.Reserved1)-60]

// 鳴らす流れ。輪は 48 kHz で約 170 ms を持つ。
//
// audio_close が解放する。0 は無い。
type AudioStream uintptr

// 録る流れ。
//
// audio_capture_close が解放する。0 は無い。
type AudioCapture uintptr

// 出口と入口の種類。
type AudioKind uint32

const (
	AudioKindSpeaker AudioKind = 0
	AudioKindHeadphone AudioKind = 1
	AudioKindLine AudioKind = 2
	AudioKindDisplay AudioKind = 3
	AudioKindDigital AudioKind = 4
	// 遠隔デスクトップの相手。
	AudioKindRemote AudioKind = 5
	AudioKindOther AudioKind = 6
	AudioKindMicrophone AudioKind = 7
)

// 刺す口に物が刺さっているか。
type AudioJack uint32

const (
	// 分からない。つながったままの装置も none。
	AudioJackNone AudioJack = 0
	AudioJackEmpty AudioJack = 1
	AudioJackPlugged AudioJack = 2
)

// 出入口の先の物のつながり方。
type AudioConnectivity uint32

const (
	// 刺す口。刺さった物は jack が言う。
	AudioConnectivityJack AudioConnectivity = 0
	// つながったままの装置（内蔵のスピーカーとマイク、USB の音の装置、遠隔の相手）。
	AudioConnectivityFixed AudioConnectivity = 1
	// 内蔵の装置と刺す口の両方。jack は刺す口のこと。
	AudioConnectivityJackAndFixed AudioConnectivity = 2
)

// 刺す口の色。人が同じ形の口を見分ける印。
type AudioColor uint32

const (
	AudioColorUnknown AudioColor = 0
	AudioColorBlack AudioColor = 1
	AudioColorGrey AudioColor = 2
	AudioColorBlue AudioColor = 3
	AudioColorGreen AudioColor = 4
	AudioColorRed AudioColor = 5
	AudioColorOrange AudioColor = 6
	AudioColorYellow AudioColor = 7
	AudioColorPurple AudioColor = 8
	AudioColorPink AudioColor = 9
	AudioColorWhite AudioColor = 10
	AudioColorOther AudioColor = 11
)

// 出入口が機械のどこにあるか。装置が自分で言う場所で、言わなければ unknown（画面の音は unknown）。
type AudioPlace uint32

const (
	AudioPlaceUnknown AudioPlace = 0
	// 本体の背面。
	AudioPlaceRear AudioPlace = 1
	AudioPlaceFront AudioPlace = 2
	AudioPlaceLeft AudioPlace = 3
	AudioPlaceRight AudioPlace = 4
	AudioPlaceTop AudioPlace = 5
	AudioPlaceBottom AudioPlace = 6
	AudioPlaceDriveBay AudioPlace = 7
	// 本体の中。蓋を開けないと届かない（内蔵のスピーカーなど）。
	AudioPlaceInside AudioPlace = 8
	// 本体と別の箱（ドッキングステーションなど）。
	AudioPlaceDock AudioPlace = 9
	// 持ち運ぶ機械の蓋。
	AudioPlaceLid AudioPlace = 10
)

// 刺す口の形。人に見せる名前を分けるものだけ。
type AudioConnector uint32

const (
	AudioConnectorUnknown AudioConnector = 0
	// デジタルなら同軸。
	AudioConnectorRca AudioConnector = 1
	AudioConnectorOptical AudioConnector = 2
	AudioConnectorHdmi AudioConnector = 3
	AudioConnectorDisplayport AudioConnector = 4
)

// 鳴らすか録るか。
type AudioDirection uint32

const (
	AudioDirectionOutput AudioDirection = 0
	AudioDirectionInput AudioDirection = 1
)

// 装置の形式：rate の Hz、channels の数、bits の標本が container byte の中で左に寄る。
type AudioDeviceFormat struct {
	Rate uint32
	Channels uint16
	Bits uint8
	Container uint8
}

var _ = [1]struct{}{}[unsafe.Sizeof(AudioDeviceFormat{})-8]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioDeviceFormat{}.Channels)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioDeviceFormat{}.Bits)-6]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioDeviceFormat{}.Container)-7]

// 標本の大きさ：bits の標本が container byte の中で左に寄る。
type AudioSize struct {
	Bits uint8
	Container uint8
}

var _ = [1]struct{}{}[unsafe.Sizeof(AudioSize{})-2]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioSize{}.Container)-1]

// 出入口の一覧のスナップショット。項の文と並びはこのオブジェクトの中を指し、放すまで有効。
//
// audio_port_list_release が解放する。0 は無い。
type AudioPortList uintptr

// 出入口一つと、サービスの今の決め。形式は rates、sizes、channels の範囲の組で、どの組も開ける。
type AudioPort struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 開くときの形式（選んだものか既定）。
	Format AudioDeviceFormat
	// 申告の間変わらず、使い直さない。
	Id uint32
	Direction AudioDirection
	Kind AudioKind
	Jack AudioJack
	Connectivity AudioConnectivity
	Place AudioPlace
	// 刺さった物で変わる。
	Connector AudioConnector
	Color AudioColor
	// 偽：開けない（装置が止まっている）。
	Available uint32
	// 今これが使われている（出口は鳴らし、入口は録る入口として選ばれている）。
	Playing uint32
	// 止めた後に動かすと、受け手が音を出し始めるまで 1 秒を超えることがある（時計の止まるデジタルの出口）。
	SlowRestart uint32
	ChannelsLow uint32
	ChannelsHigh uint32
	Reserved1 uint32
	// 開ける率（Hz、小さい順）。
	Rates unsafe.Pointer
	RatesCount uint64
	// 開ける標本の大きさ（小さい順）。
	Sizes unsafe.Pointer
	SizesCount uint64
	// 相手が名乗る名前（画面の製品名、遠隔の相手の機械の名前）。言語によらない。無ければ空。
	Peer unsafe.Pointer
	PeerBytes uint64
	// 起動をまたいで同じ語。設定の装置の鍵にする。
	Key unsafe.Pointer
	KeyBytes uint64
	// 人に見せる名前。一覧を取った時の言語で、種類、場所、色、刺す口、相手の名前から組み、同じ名前が一覧に二つ以上
	// あれば番号を足す。
	Label unsafe.Pointer
	LabelBytes uint64
}

// SetRates は rates に v を置く。s は v より長く生きない。
func (s *AudioPort) SetRates(v []uint32) {
	s.Rates = unsafe.Pointer(unsafe.SliceData(v))
	s.RatesCount = uint64(len(v))
}

// RatesSlice は rates の指すメモリ（写さない）。
func (s *AudioPort) RatesSlice() []uint32 {
	return unsafe.Slice((*uint32)(s.Rates), s.RatesCount)
}

// SetSizes は sizes に v を置く。s は v より長く生きない。
func (s *AudioPort) SetSizes(v []AudioSize) {
	s.Sizes = unsafe.Pointer(unsafe.SliceData(v))
	s.SizesCount = uint64(len(v))
}

// SizesSlice は sizes の指すメモリ（写さない）。
func (s *AudioPort) SizesSlice() []AudioSize {
	return unsafe.Slice((*AudioSize)(s.Sizes), s.SizesCount)
}

// SetPeer は peer に v を置く。s は v より長く生きない。
func (s *AudioPort) SetPeer(v string) {
	s.Peer = unsafe.Pointer(unsafe.StringData(v))
	s.PeerBytes = uint64(len(v))
}

// PeerString は peer を写した文字列。
func (s *AudioPort) PeerString() string {
	return string(unsafe.Slice((*byte)(s.Peer), s.PeerBytes))
}

// SetKey は key に v を置く。s は v より長く生きない。
func (s *AudioPort) SetKey(v string) {
	s.Key = unsafe.Pointer(unsafe.StringData(v))
	s.KeyBytes = uint64(len(v))
}

// KeyString は key を写した文字列。
func (s *AudioPort) KeyString() string {
	return string(unsafe.Slice((*byte)(s.Key), s.KeyBytes))
}

// SetLabel は label に v を置く。s は v より長く生きない。
func (s *AudioPort) SetLabel(v string) {
	s.Label = unsafe.Pointer(unsafe.StringData(v))
	s.LabelBytes = uint64(len(v))
}

// LabelString は label を写した文字列。
func (s *AudioPort) LabelString() string {
	return string(unsafe.Slice((*byte)(s.Label), s.LabelBytes))
}

// AudioPort の最初の版の大きさ。
const AudioPortFirstBytes = 152

var _ = [1]struct{}{}[unsafe.Sizeof(AudioPort{})-152]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioPort{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioPort{}.Format)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioPort{}.Id)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioPort{}.Direction)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioPort{}.Kind)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioPort{}.Jack)-28]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioPort{}.Connectivity)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioPort{}.Place)-36]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioPort{}.Connector)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioPort{}.Color)-44]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioPort{}.Available)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioPort{}.Playing)-52]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioPort{}.SlowRestart)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioPort{}.ChannelsLow)-60]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioPort{}.ChannelsHigh)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioPort{}.Reserved1)-68]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioPort{}.Rates)-72]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioPort{}.Sizes)-88]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioPort{}.Peer)-104]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioPort{}.Key)-120]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioPort{}.Label)-136]

// 録る許しの状態。
type AudioPermitState uint32

const (
	// 初めて開こうとして、まだ決まっていない。
	AudioPermitStateAsked AudioPermitState = 0
	AudioPermitStateAllowed AudioPermitState = 1
	AudioPermitStateRefused AudioPermitState = 2
)

// 録る許し一つ：利用者 user のプログラム program（起動をまたいで同じ番号）の状態。
type AudioPermitEntry struct {
	User uint32
	State AudioPermitState
	Program uint64
}

var _ = [1]struct{}{}[unsafe.Sizeof(AudioPermitEntry{})-16]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioPermitEntry{}.State)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(AudioPermitEntry{}.Program)-8]

// 身元の級。
type Class uint32

const (
	ClassUser Class = 0
	ClassAdmin Class = 1
	ClassSystem Class = 2
)

// カーネルが証明するプロセスの身元。アプリは書けない。
type Identity struct {
	// 利用者の番号。0 はシステム。
	User uint32
	// セッションの番号。0 はセッションの外。
	Session uint32
	Class Class
	Reserved uint32
	// プログラムの番号：世代の登録簿の項から決まり、更新しても置き場所を変えても変わらない。0 は最初のプロセスだけ。
	Program uint64
}

var _ = [1]struct{}{}[unsafe.Sizeof(Identity{})-24]
var _ = [1]struct{}{}[unsafe.Offsetof(Identity{}.Session)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(Identity{}.Class)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(Identity{}.Reserved)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(Identity{}.Program)-16]

// channel_receive の選び。
type ChannelReceiveOptions uint32

const (
	// 次のメッセージを残し、その大きさだけを返す（添え物も受けない）。
	ChannelReceiveOptionsPeek ChannelReceiveOptions = 1 << 1
	// 次のメッセージを容量までコピーして捨て、添え物を閉じ、全部の大きさを返す。
	ChannelReceiveOptionsDiscard ChannelReceiveOptions = 1 << 2
)

// channel_receive_from が書くメッセージの記録。
type ChannelMessage struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 添え物のハンドル。無い時と peek、discard では -1。
	Attached Handle
	Reserved1 uint32
	// 送った時のアプリの識別子（カーネルが証明する）。一つのアプリのスレッドは、接続と渡された端をまたいでも同じ値。
	SenderApp uint64
}

// ChannelMessage の最初の版の大きさ。
const ChannelMessageFirstBytes = 24

var _ = [1]struct{}{}[unsafe.Sizeof(ChannelMessage{})-24]
var _ = [1]struct{}{}[unsafe.Offsetof(ChannelMessage{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(ChannelMessage{}.Attached)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(ChannelMessage{}.Reserved1)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(ChannelMessage{}.SenderApp)-16]

// どの装置も持つ性質：バスの名前（下の device_bus_*）。
const DevicePropertyBus uint32 = 1751215105

// 根。
const DeviceBusRoot uint32 = 1919905536

// PCI の機能（PCI Express Base 6.0 の 7.5.1 の構成の頭）。
const DeviceBusPci uint32 = 1885563136

const DevicePciVendor uint32 = 1885563137

const DevicePciDevice uint32 = 1885563138

// 24 bit の class code（class、subclass、prog-if）。
const DevicePciClass uint32 = 1885563139

const DevicePciRevision uint32 = 1885563140

const DevicePciSubsystemVendor uint32 = 1885563141

const DevicePciSubsystem uint32 = 1885563142

// 機能の住所を一語で：segment 16 bit、bus 8 bit、device 5 bit、function 3 bit（ARI の機能は devfn の 8 bit 全部）。
const DevicePciAddress uint32 = 1885563143

// SR-IOV の VF なら 1。
const DevicePciVirtual uint32 = 1885563144

// 起動の画面（firmware が組んで OS へ渡した画面。バス device_bus_fixed の装置 "boot-screen" の性質）。
// 画素の記憶を資源に持つ装置の台帳の id。画素の記憶が RAM にある画面には無い。
const DeviceScreenOwner uint32 = 1935897089

const DeviceScreenWidth uint32 = 1935897090

const DeviceScreenHeight uint32 = 1935897091

const DeviceScreenPitch uint32 = 1935897092

// 画素の形式。
const DeviceScreenFormat uint32 = 1935897093

// 画素の記憶の物理の番地。
const DeviceScreenAddress uint32 = 1935897094

// 画素の記憶の byte の数（pitch × height）。
const DeviceScreenSize uint32 = 1935897095

// USB の装置。装置は上の hub の port の子で、根の hub の装置は制御器の機能の子。
const DeviceBusUsb uint32 = 1970496000

// USB の interface。装置の子で、級と番号のほかに装置の vendor・product・速さを持つ。
const DeviceBusUsbInterface uint32 = 1970497792

const DeviceUsbVendor uint32 = 1970496001

const DeviceUsbProduct uint32 = 1970496002

const DeviceUsbRelease uint32 = 1970496003

// 24 bit：class、subclass、protocol。装置か interface の。
const DeviceUsbClass uint32 = 1970496004

const DeviceUsbInterface uint32 = 1970496005

// device_usb_speed の値。
const DeviceUsbSpeed uint32 = 1970496006

// USB の装置の速さ（USB 2.0 の 4.2.1、USB 3.2 の 3.2.1）。値は速さの順。
type DeviceUsbSpeedValue uint32

const (
	// 1.5 Mb/s。
	DeviceUsbSpeedValueLow DeviceUsbSpeedValue = 0
	// 12 Mb/s。
	DeviceUsbSpeedValueFull DeviceUsbSpeedValue = 1
	// 480 Mb/s。
	DeviceUsbSpeedValueHigh DeviceUsbSpeedValue = 2
	DeviceUsbSpeedValueGen1x1 DeviceUsbSpeedValue = 3
	DeviceUsbSpeedValueGen1x2 DeviceUsbSpeedValue = 4
	DeviceUsbSpeedValueGen2x1 DeviceUsbSpeedValue = 5
	DeviceUsbSpeedValueGen2x2 DeviceUsbSpeedValue = 6
)

// HID の装置（HID 1.11）。transport（USB、I2C、利用者の空間）の装置の子。
const DeviceBusHid uint32 = 1751737344

const DeviceHidVendor uint32 = 1751737345

const DeviceHidProduct uint32 = 1751737346

const DeviceHidVersion uint32 = 1751737347

// 一番上の collection の (usage page << 16 | usage)。複数ありうる。
const DeviceHidUsage uint32 = 1751737348

// report の記述子の byte。
const DeviceHidDescriptor uint32 = 1751737349

// transport の装置のバスの名前。
const DeviceHidTransport uint32 = 1751737350

// transport が知る入力の report の最大の頻度（毎秒）。知らなければ無い。
const DeviceHidRate uint32 = 1751737351

// HDA の codec の機能群（HDA 1.0a の 7.3.4.1、7.3.4.4）。HDA の制御器の実装が出す。
const DeviceBusHda uint32 = 1751408896

// Vendor ID の上の 16 bit。
const DeviceHdaVendor uint32 = 1751408897

// Vendor ID の下の 16 bit。
const DeviceHdaDevice uint32 = 1751408898

const DeviceHdaSubsystem uint32 = 1751408899

const DeviceHdaRevision uint32 = 1751408900

// Function Group Type の Node Type：1 audio、2 modem。
const DeviceHdaGroup uint32 = 1751408901

// codec の番地（0 から 14）。
const DeviceHdaAddress uint32 = 1751408902

// ACPI の名前空間の節（Device と ThermalZone）。
const DeviceBusAcpi uint32 = 1633906688

// _HID と _CID の字の byte。_CID は複数ありうる。
const DeviceAcpiId uint32 = 1633906689

const DeviceAcpiUid uint32 = 1633906690

// 名前空間の道（"\_SB.PCI0.GPP0"）。
const DeviceAcpiPath uint32 = 1633906691

// TPM 2.0 の装置（MSFT0101）の、ACPI の TPM2 表の Start Method（TCG ACPI Specification 1.5 の 3.2）。
const DeviceAcpiTpmStart uint32 = 1633906692

// TPM2 表の Address of CRB Control Area か FIFO Base Address。
const DeviceAcpiTpmControl uint32 = 1633906693

// TPM2 表の Start Method Specific Parameters の byte。
const DeviceAcpiTpmParams uint32 = 1633906694

// 節の種類：device_acpi_kind_*。
const DeviceAcpiKind uint32 = 1633906695

// Device：_HID か _CID を持つ。
const DeviceAcpiKindDevice uint32 = 1

// ThermalZone（ACPI 6.5 の 11 章）。
const DeviceAcpiKindThermalZone uint32 = 2

// WMI（PNP0C14 の装置の _WDG の要素）。PNP0C14 の記録の子。
const DeviceBusWmi uint32 = 2003659008

// GUID の 16 byte（_WDG の並びのまま）。
const DeviceWmiGuid uint32 = 2003659009

// 2 字の ObjectId。事象には無い。
const DeviceWmiObject uint32 = 2003659010

// 事象の Notify の値。事象だけ。
const DeviceWmiNotify uint32 = 2003659011

const DeviceWmiInstances uint32 = 2003659012

// device_wmi_flag_* の bit。
const DeviceWmiFlags uint32 = 2003659013

// WCxx で収集の始まりと終わりを知らせる。
const DeviceWmiFlagExpensive uint32 = 1

// データの塊でなく WMxx の方法の組。
const DeviceWmiFlagMethod uint32 = 2

// 塊は一つの ASCIZ の文字列。
const DeviceWmiFlagString uint32 = 4

// 事象。
const DeviceWmiFlagEvent uint32 = 8

// 機械が最初から持つ物（起動の画面）。名前で引く。
const DeviceBusFixed uint32 = 1718188032

const DeviceFixedName uint32 = 1718188033

// 実装が提供するものの種類（device_offer の kind）。
const DeviceOfferDisk uint32 = 1868981249

const DeviceOfferNet uint32 = 1868983809

const DeviceOfferAudio uint32 = 1868980481

const DeviceOfferInput uint32 = 1868982529

const DeviceOfferScreen uint32 = 1868985089

const DeviceOfferGpu uint32 = 1868982017

// 実装の名（台帳の driver と filter の名）の byte の数の上限。
const DeviceDriverMax uint32 = 47

// 割り込みの届け先の CPU が決まっていない（GPIO、子の割り込み）。
const DeviceCpuAny uint32 = 4294967295

// 装置の状態。
type DeviceState uint32

const (
	// 持ち主が無く、結ぶ実装も無い。
	DeviceStateUnbound DeviceState = 0
	// 受け渡しの途中か、実装が立ち上げている。
	DeviceStateAttaching DeviceState = 1
	// 実装、装置を持つプログラム、カーネルの部品か HAL が持っている。
	DeviceStateRunning DeviceState = 2
	// 持ち主は無い。結んだ実装が持てなかったか止まった。理由は reason。
	DeviceStateFailed DeviceState = 3
	// 持ち主が手放している。
	DeviceStateDetaching DeviceState = 4
	// 持ち主は無い。装置の管理者がプロセスの実装の像を選び、その像の claim を待つ。driver はその像の名。
	DeviceStateWaiting DeviceState = 6
	// 装置の管理者が装置を戻している（why）。
	DeviceStateRecovering DeviceState = 7
	// 持ち主は無い。前の持ち主の後に戻せなかった（why、why_device）。
	DeviceStateUnrecovered DeviceState = 8
	// 組の claim が一員として押さえている（driver は claim のプログラムの名、why_device は claim した装置）。
	DeviceStateHeld DeviceState = 9
	// 持ち主は無い。誰にも渡さない（why）。
	DeviceStateRefused DeviceState = 10
)

// 状態の理由。
type DeviceWhy uint32

const (
	DeviceWhyNone DeviceWhy = 0
	// unbound：バスがこの装置を同じ装置のほかの記録の実装に使わせている。返されると結ぶ。
	DeviceWhyBusBusy DeviceWhy = 1
	// unbound：組のほかの一員がプロセスの実装を待つか持つ（why_device）。
	DeviceWhyGroupClaim DeviceWhy = 2
	// unbound：組のほかの一員にカーネルの実装が結ばれている（why_device）。
	DeviceWhyGroupKernel DeviceWhy = 3
	// recovering：戻しの途中。
	DeviceWhyResetting DeviceWhy = 4
	// recovering：リセットの後、機能が初期化の途中で生きている（PCIe 5.0 の 2.3.1、6.6.2）。
	DeviceWhyInitializing DeviceWhy = 5
	// recovering：機械の眠りの間、戻しを止めた。目覚めの後に続ける。
	DeviceWhyPaused DeviceWhy = 6
	// unrecovered：バスが装置を戻す方法を持たない。
	DeviceWhyNoReset DeviceWhy = 7
	// unrecovered：範囲のリセットの範囲に外せない持ち主がいる（why_device）。
	DeviceWhyScopeHolder DeviceWhy = 8
	// unrecovered：上の port の hot-plug を firmware が持つ。
	DeviceWhyFirmwareSlot DeviceWhy = 9
	// unrecovered：範囲に HAL が動かす機械の装置がいる（why_device）。
	DeviceWhyMachineBelow DeviceWhy = 10
	// unrecovered：リセットの後 1.0 s を越えて答えない。
	DeviceWhyNoAnswer DeviceWhy = 11
	// unrecovered：範囲のリセットを立てても効いた印が出ない。
	DeviceWhyResetNoEffect DeviceWhy = 12
	// refused：firmware が級の規格の受け渡しで手放さない。
	DeviceWhyFirmwareHeld DeviceWhy = 13
	// refused：装置の DMA を安全に通せない。reason にバスの理由。
	DeviceWhyDmaUnsafe DeviceWhy = 14
)

// 装置の電源の状態。
type DevicePower uint32

const (
	DevicePowerD0 DevicePower = 0
	DevicePowerD3hot DevicePower = 1
	DevicePowerD3cold DevicePower = 2
)

// 最後の claim を断った時、装置の要求が claim の物の外へ届いた所。
type DeviceReach uint32

const (
	// IOMMU が DMA を訳さない：DMA は物理の記憶の全部へ届く。
	DeviceReachPhysical DeviceReach = 1 << 0
	// IOMMU が claim の領域への項の切替えの終わりを確かめない。
	DeviceReachUnconfirmed DeviceReach = 1 << 1
	// IOMMU が機能の割り込みの要求を再割り当てすると言えない。
	DeviceReachInterrupts DeviceReach = 1 << 2
)

// 性質。size が 0 なら value は数。size が正なら value は装置の data の中の位置で、そこから size byte が値。同じ鍵が
// 複数あってよい（ACPI の _CID）。
type DeviceProperty struct {
	Key uint32
	Size uint32
	Value uint64
}

var _ = [1]struct{}{}[unsafe.Sizeof(DeviceProperty{})-16]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceProperty{}.Size)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceProperty{}.Value)-8]

// 実装がこの装置で提供するもの（ディスク、NIC、音の出口、画面）。kind は device_offer_*、label は人に見せる短い名。
type DeviceOffer struct {
	Kind uint32
	Instance uint32
	Label [40]byte
}

var _ = [1]struct{}{}[unsafe.Sizeof(DeviceOffer{})-48]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceOffer{}.Instance)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceOffer{}.Label)-8]

// filter が機能の実装の上か下か。
type DeviceLayerPlace uint32

const (
	DeviceLayerPlaceUpper DeviceLayerPlace = 1
	DeviceLayerPlaceLower DeviceLayerPlace = 2
)

// 装置に重なる実装（filter）の一つ。
type DeviceLayer struct {
	Place DeviceLayerPlace
	// filter の像の名。
	Name [48]byte
}

var _ = [1]struct{}{}[unsafe.Sizeof(DeviceLayer{})-52]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceLayer{}.Name)-4]

// 割り込みの届け方。
type DeviceInterruptWay uint32

const (
	// message の割り込み（PCI Express の MSI と MSI-X）。
	DeviceInterruptWayMessage DeviceInterruptWay = 0
	// 機械の割り込み制御器の入力の線（ACPI の機械では GSI）。
	DeviceInterruptWayLine DeviceInterruptWay = 1
	// GPIO の pin の割り込み。
	DeviceInterruptWayGpio DeviceInterruptWay = 2
	// 親の実装が自分の handler から配る子の割り込み。
	DeviceInterruptWayChild DeviceInterruptWay = 3
)

// 装置の割り込みの一本。数は起動からの累積。
type DeviceInterrupt struct {
	// 装置の中の名。バスが付ける。
	Name [32]byte
	Way DeviceInterruptWay
	// 今の届け先の CPU の番号。device_cpu_any は固定の届け先を持たない。
	Cpu uint32
	// IOMMU の割り込みの再割り当てを通る。
	Remapped uint32
	Reserved uint32
	// 入口に入った数。
	Delivered uint64
	// handler が自分の事象でないと答えた数。
	Unanswered uint64
	// handler が装置を静められず、線を塞いだまま返した数。
	Held uint64
	// その要求の ID の割り込みの要求を、IOMMU の割り込みの再割り当てが断った数。
	Faults uint64
}

var _ = [1]struct{}{}[unsafe.Sizeof(DeviceInterrupt{})-80]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceInterrupt{}.Way)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceInterrupt{}.Cpu)-36]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceInterrupt{}.Remapped)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceInterrupt{}.Reserved)-44]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceInterrupt{}.Delivered)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceInterrupt{}.Unanswered)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceInterrupt{}.Held)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceInterrupt{}.Faults)-72]

// 台帳の装置の一件（device_ledger_item）。text と並びの欄は写しの中を指し、次の device_ledger_update か写しを放すまで
// 読める。
type DeviceRecord struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 起動の間、二度と使わない番号。
	Id uint32
	// 親の番号。根の子は根を指す。根の parent は 0。
	Parent uint32
	// この記録が変わった台帳の世代。
	Generation uint64
	// device_property_bus と同じ。
	Bus uint32
	State DeviceState
	// failed：持てなかったか止まったわけの負の結果コード。refused の dma_unsafe：バスのわけ。unbound と waiting：最後の
	// claim を断ったわけ（0 は断っていない）。
	Reason int32
	Power DevicePower
	// 近い NUMA node。-1 は知らない。
	Node int32
	Reserved1 uint32
	// 装置が言う名。空は言わない。
	Name unsafe.Pointer
	NameBytes uint64
	// バスの中の場所。
	Location unsafe.Pointer
	LocationBytes uint64
	// 持っている実装の名。プロセスの実装はプログラムの名。waiting は待つ像の名、held は組の claim のプログラムの名、
	// unbound で reason が負なら最後に断った claim の名。
	Driver unsafe.Pointer
	DriverBytes uint64
	// unbound と waiting で reason が負：最後の claim を断った時に装置の要求が届いた所。
	Reach DeviceReach
	Why DeviceWhy
	// 理由の装置の id。0 は無い。
	WhyDevice uint32
	// waiting で待つ像のマニフェストの役割の bit。ほかの状態では 0。
	DriverRoles uint32
	// waiting で待つ像のマニフェストの能力の bit。ほかの状態では 0。
	DriverCaps uint64
	Properties unsafe.Pointer
	PropertiesCount uint64
	Offers unsafe.Pointer
	OffersCount uint64
	// 依存先の装置の id。
	Depends unsafe.Pointer
	DependsCount uint64
	// 重なる filter。縦の順に下から：下の filter（バスに近い方から）、上の filter（機能の実装に近い方から）。
	Layers unsafe.Pointer
	LayersCount uint64
	Interrupts unsafe.Pointer
	InterruptsCount uint64
	// 性質の byte の区画（device_property の value の位置が指す）。
	Data unsafe.Pointer
	DataCount uint64
}

// SetName は name に v を置く。s は v より長く生きない。
func (s *DeviceRecord) SetName(v string) {
	s.Name = unsafe.Pointer(unsafe.StringData(v))
	s.NameBytes = uint64(len(v))
}

// NameString は name を写した文字列。
func (s *DeviceRecord) NameString() string {
	return string(unsafe.Slice((*byte)(s.Name), s.NameBytes))
}

// SetLocation は location に v を置く。s は v より長く生きない。
func (s *DeviceRecord) SetLocation(v string) {
	s.Location = unsafe.Pointer(unsafe.StringData(v))
	s.LocationBytes = uint64(len(v))
}

// LocationString は location を写した文字列。
func (s *DeviceRecord) LocationString() string {
	return string(unsafe.Slice((*byte)(s.Location), s.LocationBytes))
}

// SetDriver は driver に v を置く。s は v より長く生きない。
func (s *DeviceRecord) SetDriver(v string) {
	s.Driver = unsafe.Pointer(unsafe.StringData(v))
	s.DriverBytes = uint64(len(v))
}

// DriverString は driver を写した文字列。
func (s *DeviceRecord) DriverString() string {
	return string(unsafe.Slice((*byte)(s.Driver), s.DriverBytes))
}

// SetProperties は properties に v を置く。s は v より長く生きない。
func (s *DeviceRecord) SetProperties(v []DeviceProperty) {
	s.Properties = unsafe.Pointer(unsafe.SliceData(v))
	s.PropertiesCount = uint64(len(v))
}

// PropertiesSlice は properties の指すメモリ（写さない）。
func (s *DeviceRecord) PropertiesSlice() []DeviceProperty {
	return unsafe.Slice((*DeviceProperty)(s.Properties), s.PropertiesCount)
}

// SetOffers は offers に v を置く。s は v より長く生きない。
func (s *DeviceRecord) SetOffers(v []DeviceOffer) {
	s.Offers = unsafe.Pointer(unsafe.SliceData(v))
	s.OffersCount = uint64(len(v))
}

// OffersSlice は offers の指すメモリ（写さない）。
func (s *DeviceRecord) OffersSlice() []DeviceOffer {
	return unsafe.Slice((*DeviceOffer)(s.Offers), s.OffersCount)
}

// SetDepends は depends に v を置く。s は v より長く生きない。
func (s *DeviceRecord) SetDepends(v []uint32) {
	s.Depends = unsafe.Pointer(unsafe.SliceData(v))
	s.DependsCount = uint64(len(v))
}

// DependsSlice は depends の指すメモリ（写さない）。
func (s *DeviceRecord) DependsSlice() []uint32 {
	return unsafe.Slice((*uint32)(s.Depends), s.DependsCount)
}

// SetLayers は layers に v を置く。s は v より長く生きない。
func (s *DeviceRecord) SetLayers(v []DeviceLayer) {
	s.Layers = unsafe.Pointer(unsafe.SliceData(v))
	s.LayersCount = uint64(len(v))
}

// LayersSlice は layers の指すメモリ（写さない）。
func (s *DeviceRecord) LayersSlice() []DeviceLayer {
	return unsafe.Slice((*DeviceLayer)(s.Layers), s.LayersCount)
}

// SetInterrupts は interrupts に v を置く。s は v より長く生きない。
func (s *DeviceRecord) SetInterrupts(v []DeviceInterrupt) {
	s.Interrupts = unsafe.Pointer(unsafe.SliceData(v))
	s.InterruptsCount = uint64(len(v))
}

// InterruptsSlice は interrupts の指すメモリ（写さない）。
func (s *DeviceRecord) InterruptsSlice() []DeviceInterrupt {
	return unsafe.Slice((*DeviceInterrupt)(s.Interrupts), s.InterruptsCount)
}

// SetData は data に v を置く。s は v より長く生きない。
func (s *DeviceRecord) SetData(v []uint8) {
	s.Data = unsafe.Pointer(unsafe.SliceData(v))
	s.DataCount = uint64(len(v))
}

// DataSlice は data の指すメモリ（写さない）。
func (s *DeviceRecord) DataSlice() []uint8 {
	return unsafe.Slice((*uint8)(s.Data), s.DataCount)
}

// DeviceRecord の最初の版の大きさ。
const DeviceRecordFirstBytes = 216

var _ = [1]struct{}{}[unsafe.Sizeof(DeviceRecord{})-216]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceRecord{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceRecord{}.Id)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceRecord{}.Parent)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceRecord{}.Generation)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceRecord{}.Bus)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceRecord{}.State)-28]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceRecord{}.Reason)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceRecord{}.Power)-36]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceRecord{}.Node)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceRecord{}.Reserved1)-44]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceRecord{}.Name)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceRecord{}.Location)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceRecord{}.Driver)-80]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceRecord{}.Reach)-96]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceRecord{}.Why)-100]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceRecord{}.WhyDevice)-104]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceRecord{}.DriverRoles)-108]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceRecord{}.DriverCaps)-112]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceRecord{}.Properties)-120]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceRecord{}.Offers)-136]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceRecord{}.Depends)-152]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceRecord{}.Layers)-168]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceRecord{}.Interrupts)-184]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceRecord{}.Data)-200]

// 接続の link（ACPI 6.5 の 6.4.3.8.1 GPIO Connection Descriptor、6.4.3.8.2 GenericSerialBus Connection Descriptors）。
type DeviceLink uint32

const (
	DeviceLinkGpio DeviceLink = 0
	DeviceLinkI2c DeviceLink = 1
	DeviceLinkSpi DeviceLink = 2
	DeviceLinkUart DeviceLink = 3
	DeviceLinkCsi2 DeviceLink = 4
)

// 接続の旗。
type DeviceConnectionFlags uint32

const (
	// ほかの装置と分ける（_SHR）。
	DeviceConnectionFlagsShared DeviceConnectionFlags = 1 << 0
	// 直列のバス：やり取りを装置が始める（_SLV）。
	DeviceConnectionFlagsDeviceStarts DeviceConnectionFlags = 1 << 1
	// GPIO：割り込みの接続（GpioInt）。無ければ IO の接続（GpioIo）。
	DeviceConnectionFlagsGpioInterrupt DeviceConnectionFlags = 1 << 2
	// GpioInt：edge で伝える。無ければ level（_MOD）。
	DeviceConnectionFlagsGpioEdge DeviceConnectionFlags = 1 << 3
	// GpioInt：系を起こせる（_WKC）。
	DeviceConnectionFlagsGpioWake DeviceConnectionFlags = 1 << 4
)

// GpioInt の極性（_POL）。
type DeviceGpioPolarity uint8

const (
	DeviceGpioPolarityActiveHigh DeviceGpioPolarity = 0
	DeviceGpioPolarityActiveLow DeviceGpioPolarity = 1
	DeviceGpioPolarityActiveBoth DeviceGpioPolarity = 2
)

// GpioIo の向きの制限（_IOR）。
type DeviceGpioRestriction uint8

const (
	// 入りにも出にも使える。
	DeviceGpioRestrictionAny DeviceGpioRestriction = 0
	DeviceGpioRestrictionInput DeviceGpioRestriction = 1
	DeviceGpioRestrictionOutput DeviceGpioRestriction = 2
	// 形を明に変えるまで保つ。
	DeviceGpioRestrictionPreserve DeviceGpioRestriction = 3
)

// UART の parity（_PAR）。
type DeviceUartParity uint8

const (
	DeviceUartParityNone DeviceUartParity = 0
	DeviceUartParityEven DeviceUartParity = 1
	DeviceUartParityOdd DeviceUartParity = 2
	DeviceUartParityMark DeviceUartParity = 3
	DeviceUartParitySpace DeviceUartParity = 4
)

// GPIO の接続。pin の番号は提供者の中の 0 からの番号で、pin_first から pin_count 個。
type DeviceGpio struct {
	Polarity DeviceGpioPolarity
	// _PPI の値：0 既定、1 pull up、2 pull down、3 無し。0x80 から 0xff は提供者の作り手が決める値。
	Pull uint8
	Restriction DeviceGpioRestriction
	Reserved uint8
	// 出すときの力、百分の一 mA（_DRS）。0 は既定。
	DriveStrength uint16
	// 割り込みの揺れの除き、百分の一 ms（_DBT）。0 は除かない。
	Debounce uint16
	PinFirst uint32
	PinCount uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(DeviceGpio{})-16]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceGpio{}.Pull)-1]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceGpio{}.Restriction)-2]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceGpio{}.Reserved)-3]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceGpio{}.DriveStrength)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceGpio{}.Debounce)-6]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceGpio{}.PinFirst)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceGpio{}.PinCount)-12]

// I2C の接続。
type DeviceI2c struct {
	// 一番速い速さ、Hz（_SPE）。
	Speed uint32
	// _ADR。
	Address uint16
	// 10 bit の番地（_MOD）。
	TenBit uint8
	Reserved uint8
}

var _ = [1]struct{}{}[unsafe.Sizeof(DeviceI2c{})-8]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceI2c{}.Address)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceI2c{}.TenBit)-6]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceI2c{}.Reserved)-7]

// SPI の接続。
type DeviceSpi struct {
	// Hz（_SPE）。
	Speed uint32
	// 装置を選ぶ値（_ADR）。
	Select uint16
	// 一番小さい転送の bit の数（_LEN）。
	Bits uint8
	// 3 線（_MOD）。
	ThreeWire uint8
	// 選ぶ線は high で選ぶ（_DPL）。
	SelectHigh uint8
	// 二つ目の相で読む（_PHA）。
	PhaseSecond uint8
	// 休みの clock は high（_POL）。
	ClockHigh uint8
	Reserved uint8
}

var _ = [1]struct{}{}[unsafe.Sizeof(DeviceSpi{})-12]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceSpi{}.Select)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceSpi{}.Bits)-6]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceSpi{}.ThreeWire)-7]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceSpi{}.SelectHigh)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceSpi{}.PhaseSecond)-9]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceSpi{}.ClockHigh)-10]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceSpi{}.Reserved)-11]

// UART の接続。
type DeviceUart struct {
	// _SPE。
	Baud uint32
	// _RXL。
	RxFifo uint16
	// _TXL。
	TxFifo uint16
	// 5 から 9（_LEN）。
	DataBits uint8
	// _STB：0 無し、1 一つ、2 一つ半、3 二つ。
	StopBits uint8
	Parity DeviceUartParity
	// 0 無し、1 線（RTS と CTS）、2 XON と XOFF（_FLC）。
	Flow uint8
	// 使う線（_LIN）：bit 7 RTS、6 CTS、5 DTR、4 DSR、3 RI、2 DTD。
	Lines uint8
	// _END。
	BigEndian uint8
	Reserved [2]uint8
}

var _ = [1]struct{}{}[unsafe.Sizeof(DeviceUart{})-16]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceUart{}.RxFifo)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceUart{}.TxFifo)-6]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceUart{}.DataBits)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceUart{}.StopBits)-9]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceUart{}.Parity)-10]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceUart{}.Flow)-11]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceUart{}.Lines)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceUart{}.BigEndian)-13]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceUart{}.Reserved)-14]

// CSI-2 の接続。
type DeviceCsi2 struct {
	// 0 は C-PHY、1 は D-PHY。
	Phy uint8
	// 受け手の口。
	LocalPort uint8
	Reserved [2]uint8
}

var _ = [1]struct{}{}[unsafe.Sizeof(DeviceCsi2{})-4]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceCsi2{}.LocalPort)-1]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceCsi2{}.Reserved)-2]

// 接続：装置がほかの装置（提供者）の GPIO の pin か直列のバスを使う。
type DeviceConnection struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Link DeviceLink
	// 同じ link の接続の中の順（_CRS の順）。
	Slot uint32
	// 提供者の装置の id。0 は記述が名指す装置が木に無い。
	Provider uint32
	// 提供者の中の口の番号（Resource Source Index）。
	Instance uint32
	Flags DeviceConnectionFlags
	Reserved1 uint32
	Detail [16]byte
}

// DetailGpio は detail を選択肢 gpio として読み書きする。
func (s *DeviceConnection) DetailGpio() *DeviceGpio {
	return (*DeviceGpio)(unsafe.Pointer(&s.Detail[0]))
}

// DetailI2c は detail を選択肢 i2c として読み書きする。
func (s *DeviceConnection) DetailI2c() *DeviceI2c {
	return (*DeviceI2c)(unsafe.Pointer(&s.Detail[0]))
}

// DetailSpi は detail を選択肢 spi として読み書きする。
func (s *DeviceConnection) DetailSpi() *DeviceSpi {
	return (*DeviceSpi)(unsafe.Pointer(&s.Detail[0]))
}

// DetailUart は detail を選択肢 uart として読み書きする。
func (s *DeviceConnection) DetailUart() *DeviceUart {
	return (*DeviceUart)(unsafe.Pointer(&s.Detail[0]))
}

// DetailCsi2 は detail を選択肢 csi2 として読み書きする。
func (s *DeviceConnection) DetailCsi2() *DeviceCsi2 {
	return (*DeviceCsi2)(unsafe.Pointer(&s.Detail[0]))
}

// DeviceConnection の最初の版の大きさ。
const DeviceConnectionFirstBytes = 48

var _ = [1]struct{}{}[unsafe.Sizeof(DeviceConnection{})-48]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceConnection{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceConnection{}.Link)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceConnection{}.Slot)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceConnection{}.Provider)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceConnection{}.Instance)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceConnection{}.Flags)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceConnection{}.Reserved1)-28]
var _ = [1]struct{}{}[unsafe.Offsetof(DeviceConnection{}.Detail)-32]

// 台帳の写し。id の順に並べて持つ。
//
// device_ledger_free が解放する。0 は無い。
type DeviceLedger uintptr

// 実装が見せる装置の口（装置ごとの道具、利用者の空間の半分の driver）。
type Device int32

const (
	// 口が知らせた（実装の ddk_interface_signal）。
	DeviceReceivable uint32 = 1
)

// 要求の入力の byte の数の上限。
const DeviceRequestInputMax uint64 = 65536

// 要求の出力の byte の数の上限。
const DeviceRequestOutputMax uint64 = 1048576

// 問う住所の family（A と AAAA）。空は両方。
type DnsFamily uint32

const (
	// A。
	DnsFamilyIpv4 DnsFamily = 1 << 0
	// AAAA。
	DnsFamilyIpv6 DnsFamily = 1 << 1
)

// 名前引きの答えの状態。
type DnsStatus uint32

const (
	DnsStatusOk DnsStatus = 0
	// 名前が無い（RCODE 3）。
	DnsStatusNxdomain DnsStatus = 1
	// 名前はあるが、その family の住所が無い。
	DnsStatusNodata DnsStatus = 2
	DnsStatusServfail DnsStatus = 3
	DnsStatusRefused DnsStatus = 4
	// 問いか答えの形の誤り。
	DnsStatusFormat DnsStatus = 5
	DnsStatusTimeout DnsStatus = 6
	// server に届かない。
	DnsStatusUnreachable DnsStatus = 7
	DnsStatusCancelled DnsStatus = 8
	// 記憶か資源が足りない。
	DnsStatusResource DnsStatus = 9
)

// net_resolve の答えの状態。
type DnsResult struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Status DnsStatus
	// 答えの残りの秒（一番短いもの）。
	Ttl uint32
}

// DnsResult の最初の版の大きさ。
const DnsResultFirstBytes = 16

var _ = [1]struct{}{}[unsafe.Sizeof(DnsResult{})-16]
var _ = [1]struct{}{}[unsafe.Offsetof(DnsResult{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(DnsResult{}.Status)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(DnsResult{}.Ttl)-12]

// 答えを一通ずつ受ける名前引き（net_connect が使う形）。
//
// dns_lookup_free が解放する。0 は無い。
type DnsLookup uintptr

// dns_lookup_take が受けた一通の答え。
type DnsAnswer struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// この答えが答える family（ipv4 か ipv6 の一つ）。
	Family DnsFamily
	Status DnsStatus
	// 0 か、問いが失敗したわけの負の結果コード。
	Result int32
	Ttl uint32
	// この問いの最後の答え。
	Last uint8
	Reserved1 [3]uint8
	Reserved2 uint32
}

// DnsAnswer の最初の版の大きさ。
const DnsAnswerFirstBytes = 32

var _ = [1]struct{}{}[unsafe.Sizeof(DnsAnswer{})-32]
var _ = [1]struct{}{}[unsafe.Offsetof(DnsAnswer{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(DnsAnswer{}.Family)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(DnsAnswer{}.Status)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(DnsAnswer{}.Result)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(DnsAnswer{}.Ttl)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(DnsAnswer{}.Last)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(DnsAnswer{}.Reserved1)-25]
var _ = [1]struct{}{}[unsafe.Offsetof(DnsAnswer{}.Reserved2)-28]

// adapter の IPv4 の構成の出どころ。
type NetworkLinkState uint32

const (
	// 装置が無い。
	NetworkLinkStateAbsent NetworkLinkState = 0
	// DHCP の答えを待っている。
	NetworkLinkStateSearching NetworkLinkState = 1
	// DHCP の住所がある。
	NetworkLinkStateLeased NetworkLinkState = 2
	// 固定の住所。
	NetworkLinkStateFixed NetworkLinkState = 3
)

// adapter の IPv6 の構成。DHCPv6 を使うかは RA の M と O の旗が決める（RFC 4861 の 4.2、RFC 8415 の 18.2 の前置き）。
type NetworkLink6State uint32

const (
	// 装置が無いか IPv6 が動いていない。
	NetworkLink6StateAbsent NetworkLink6State = 0
	// RA が DHCPv6 を求めない：住所は網の核が RA から作る。
	NetworkLink6StateSlaac NetworkLink6State = 1
	// DHCPv6 の答えを待っている。
	NetworkLink6StateSearching NetworkLink6State = 2
	// DHCPv6 から住所のほかの構成（DNS の server など）を得た（RFC 8415 の 18.2.6）。
	NetworkLink6StateStateless NetworkLink6State = 3
	// DHCPv6 の住所がある（IA_NA）。
	NetworkLink6StateLeased NetworkLink6State = 4
	// 固定の IPv6 の住所。
	NetworkLink6StateFixed NetworkLink6State = 5
)

// サービス network が持つ adapter ごとの DHCP の構成の写し。
//
// network_links_free が解放する。0 は無い。
type NetworkLinks uintptr

// 一つの adapter の DHCP の構成の今。住所、経路、DNS の server はカーネルの表（net_addresses、net_routes、
// net_dns_servers）にある。
type NetworkLink struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Adapter uint32
	State NetworkLinkState
	// leased：借りた住所の残りの秒。期限なしは 0xffffffff。
	LeaseSeconds uint32
	State6 NetworkLink6State
	// IPv6 の leased：借りた住所の有効期間のうち一番短いものの残りの秒。期限なしは 0xffffffff。
	Lease6Seconds uint32
	Reserved1 uint32
	// NTP の server：DHCPv4 の option 42（RFC 2132 の 8.3）と DHCPv6 の OPTION_NTP_SERVER（RFC 5908 の 4）。写しの中を
	// 指し、写しを放すまで読める。
	Ntp unsafe.Pointer
	NtpCount uint64
}

// SetNtp は ntp に v を置く。s は v より長く生きない。
func (s *NetworkLink) SetNtp(v []NetIp) {
	s.Ntp = unsafe.Pointer(unsafe.SliceData(v))
	s.NtpCount = uint64(len(v))
}

// NtpSlice は ntp の指すメモリ（写さない）。
func (s *NetworkLink) NtpSlice() []NetIp {
	return unsafe.Slice((*NetIp)(s.Ntp), s.NtpCount)
}

// NetworkLink の最初の版の大きさ。
const NetworkLinkFirstBytes = 48

var _ = [1]struct{}{}[unsafe.Sizeof(NetworkLink{})-48]
var _ = [1]struct{}{}[unsafe.Offsetof(NetworkLink{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(NetworkLink{}.Adapter)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(NetworkLink{}.State)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(NetworkLink{}.LeaseSeconds)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(NetworkLink{}.State6)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(NetworkLink{}.Lease6Seconds)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(NetworkLink{}.Reserved1)-28]
var _ = [1]struct{}{}[unsafe.Offsetof(NetworkLink{}.Ntp)-32]

// 文書の開き方。
type DocumentAccess uint32

const (
	// ある文書を読む。
	DocumentAccessRead DocumentAccess = 1
	// ある文書を読み書きする。
	DocumentAccessEdit DocumentAccess = 2
	// 新しい空の文書。名前が使われていれば exists。
	DocumentAccessCreate DocumentAccess = 3
	// 新しい中身。保存（か handle_close）で全部を一度に入れ替える。
	DocumentAccessReplace DocumentAccess = 4
)

// 文書の byte の錠の種類。
type DocumentClaimKind uint32

const (
	DocumentClaimKindShared DocumentClaimKind = 1
	DocumentClaimKindExclusive DocumentClaimKind = 2
)

// document_claim の length：offset から文書の終わりの先まで全部。
const DocumentWhole uint64 = 18446744073709551615

// 保存の仕方。
type DocumentCommitKind uint32

const (
	// 媒体に載るまで待つ。
	DocumentCommitKindWait DocumentCommitKind = 1
	// すぐ戻る。結果は文書のハンドルの saved で知らせる。
	DocumentCommitKindStart DocumentCommitKind = 2
	// 最後に始めた保存の結果（まだなら not_ready）。
	DocumentCommitKindResult DocumentCommitKind = 3
)

// 項の見張りが見るもの。
type EntryWatchKind uint32

const (
	// パスの最後の名前を、そのフォルダーの中で（項があってもなくても）。
	EntryWatchKindName EntryWatchKind = 1
	// パスのフォルダーの直下の全部の項（その中のフォルダーの中は見ない）。
	EntryWatchKindFolder EntryWatchKind = 2
)

// C: が読むだけのわけ。
type StoreReason uint32

const (
	// 書ける。
	StoreReasonNone StoreReason = 0
	// 媒体が書き込みを断る：C: は読むだけで開いた。
	StoreReasonMedium StoreReason = 1
	// C: を開いた後に、媒体が書き込みを断るようになった。
	StoreReasonMediumLater StoreReason = 2
	// C: を開いた後に、媒体が C: より小さくなった。
	StoreReasonSmaller StoreReason = 3
	// 保存の用意ができなかった。
	StoreReasonPrepare StoreReason = 4
	// 保存を媒体へ書けなかった。
	StoreReasonWrite StoreReason = 5
	// 変更を最後まで終えられなかった。
	StoreReasonUnfinished StoreReason = 6
	// 格納庫が自分の規則の破れを見つけた：C: の中身の確認が要る。
	StoreReasonRule StoreReason = 7
)

// フォルダーの項か開いた文書の記録。
type Entry struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 名前（残りは 0）。
	Name [256]byte
	// document か folder。
	Kind Kind
	// modified の秒の中の ns。
	ModifiedNs uint32
	Size uint64
	// 変えた時刻（壁時計の秒）。
	Modified int64
	Id uint64
	// 名前の所有者の利用者（0 はシステム）。
	Owner uint32
	Reserved1 uint32
}

// Entry の最初の版の大きさ。
const EntryFirstBytes = 304

var _ = [1]struct{}{}[unsafe.Sizeof(Entry{})-304]
var _ = [1]struct{}{}[unsafe.Offsetof(Entry{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(Entry{}.Name)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(Entry{}.Kind)-264]
var _ = [1]struct{}{}[unsafe.Offsetof(Entry{}.ModifiedNs)-268]
var _ = [1]struct{}{}[unsafe.Offsetof(Entry{}.Size)-272]
var _ = [1]struct{}{}[unsafe.Offsetof(Entry{}.Modified)-280]
var _ = [1]struct{}{}[unsafe.Offsetof(Entry{}.Id)-288]
var _ = [1]struct{}{}[unsafe.Offsetof(Entry{}.Owner)-296]
var _ = [1]struct{}{}[unsafe.Offsetof(Entry{}.Reserved1)-300]

// C: の大きさと空き。
type StoreUsage struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// C: の全体。
	Total uint64
	// 今の版の項が使う byte。
	Used uint64
	// 新しい中身が取れる byte：使われていない所から、保存を待つ変更が持つ所と、C: が自分の保存のために残す所を除く。
	Available uint64
	// 割り当ての単位。
	Block uint32
	Reason StoreReason
	// reason が失敗によるなら、その失敗の結果コード（負）。ほかは 0。
	Error int64
}

// StoreUsage の最初の版の大きさ。
const StoreUsageFirstBytes = 48

var _ = [1]struct{}{}[unsafe.Sizeof(StoreUsage{})-48]
var _ = [1]struct{}{}[unsafe.Offsetof(StoreUsage{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(StoreUsage{}.Total)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(StoreUsage{}.Used)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(StoreUsage{}.Available)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(StoreUsage{}.Block)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(StoreUsage{}.Reason)-36]
var _ = [1]struct{}{}[unsafe.Offsetof(StoreUsage{}.Error)-40]

// events_unwatch の答え。
type EventsUnwatched uint32

const (
	// その token の見張りは無い。
	EventsUnwatchedUnknown EventsUnwatched = 0
	// 外した。
	EventsUnwatchedRemoved EventsUnwatched = 1
	// もう知らせた（番地とタイマーの一度きりの見張り）。
	EventsUnwatchedNotified EventsUnwatched = 2
)

// GPU の仕事の進みを表す 64 bit の値。値は GPU が書くシステムメモリーの語で、減らない。channel でほかのプロセスへ渡せ、
// 渡した先でも同じ値を待てる。
type GpuFence int32

// fence の値一つ。イベントキューで見張る：値が届くと receivable が立ち、fence が失敗すると closed も立つ。
type GpuPoint int32

const (
	GpuPointReceivable uint32 = 1
	GpuPointClosed uint32 = 4
)

// GPU のドライバーが持つ GPU のメモリーの画像一枚。handle を持つプログラムは、その画像を同じ GPU のドライバーに
// 開かせてよい（handle が権利）。channel でほかのプロセスへ渡せる。
type GpuBuffer int32

// GPU の性質。
type GpuFlags uint32

const (
	// ディスプレイの出力を持つ（台帳の同じ装置が画面を出している）。
	GpuFlagsDisplay GpuFlags = 1 << 0
)

// 機械の GPU 一つ。
type GpuInfo struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 台帳の装置の id。
	Device uint32
	// PCI の ID。
	Vendor uint16
	DeviceId uint16
	SubsystemVendor uint16
	SubsystemId uint16
	Flags GpuFlags
	// 近い NUMA ノード（-1：分からない）。
	Node int32
	Reserved1 uint32
	// 台帳の装置の名前。残りは 0。
	Name [64]byte
	// Vulkan のドライバーの実装の鍵（拡張ポイント nocturne.vulkan.driver の実装を選ぶ語）。残りは 0。
	Driver [64]byte
}

// GpuInfo の最初の版の大きさ。
const GpuInfoFirstBytes = 160

var _ = [1]struct{}{}[unsafe.Sizeof(GpuInfo{})-160]
var _ = [1]struct{}{}[unsafe.Offsetof(GpuInfo{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(GpuInfo{}.Device)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(GpuInfo{}.Vendor)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(GpuInfo{}.DeviceId)-14]
var _ = [1]struct{}{}[unsafe.Offsetof(GpuInfo{}.SubsystemVendor)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(GpuInfo{}.SubsystemId)-18]
var _ = [1]struct{}{}[unsafe.Offsetof(GpuInfo{}.Flags)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(GpuInfo{}.Node)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(GpuInfo{}.Reserved1)-28]
var _ = [1]struct{}{}[unsafe.Offsetof(GpuInfo{}.Name)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(GpuInfo{}.Driver)-96]

// 画素の形式。
type GpuPixelFormat uint32

const (
	GpuPixelFormatNone GpuPixelFormat = 0
	GpuPixelFormatXrgb8888 GpuPixelFormat = 1
	GpuPixelFormatArgb8888 GpuPixelFormat = 2
	GpuPixelFormatXbgr8888 GpuPixelFormat = 3
	GpuPixelFormatAbgr8888 GpuPixelFormat = 4
	GpuPixelFormatXrgb2101010 GpuPixelFormat = 5
	GpuPixelFormatArgb2101010 GpuPixelFormat = 6
	GpuPixelFormatXbgr2101010 GpuPixelFormat = 7
	GpuPixelFormatAbgr2101010 GpuPixelFormat = 8
	GpuPixelFormatRgba16f GpuPixelFormat = 9
)

// layout の線形の画像：行 y が記憶の頭から y × pitch byte に始まる width 画素の format の並び。
const GpuLayoutLinear uint64 = 0

// buffer の値。画像でないメモリーは width、height、format、pitch が 0。
type GpuBufferValue struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 台帳の装置の id。
	Device uint32
	// 画素。
	Width uint32
	Height uint32
	Format GpuPixelFormat
	// 行の間の byte。線形でない layout ではドライバーの値（0 でよい）。
	Pitch uint32
	Reserved1 uint32
	// 記憶の byte。0 でない。
	Size uint64
	// gpu_layout_linear か、その GPU のドライバーが決める配置（tile の並び、圧縮）の値。
	Layout uint64
}

// GpuBufferValue の最初の版の大きさ。
const GpuBufferValueFirstBytes = 48

var _ = [1]struct{}{}[unsafe.Sizeof(GpuBufferValue{})-48]
var _ = [1]struct{}{}[unsafe.Offsetof(GpuBufferValue{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(GpuBufferValue{}.Device)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(GpuBufferValue{}.Width)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(GpuBufferValue{}.Height)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(GpuBufferValue{}.Format)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(GpuBufferValue{}.Pitch)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(GpuBufferValue{}.Reserved1)-28]
var _ = [1]struct{}{}[unsafe.Offsetof(GpuBufferValue{}.Size)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(GpuBufferValue{}.Layout)-40]

// イメージの印。
type ImageFlags uint32

const (
	// エントリーイメージ（nocturne.abi を提供する）。
	ImageFlagsEntry ImageFlags = 1 << 0
	// プロセスのプログラムのイメージ。
	ImageFlagsProgram ImageFlags = 1 << 1
)

// プロセスの中のイメージの、コードが読む部分。番地は全部マップした先の番地。
type Image struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// イメージのオフセット 0 がマップされた番地。
	Base uint64
	// イメージは [base, base + span) にある。
	Span uint64
	// エントリーポイント（プログラム、ドライバー、プロセスのランタイム）。ほかは 0。
	Entry uint64
	// 8 byte の関数の番地の並び。前から呼ぶ。
	Init Range
	// 後ろから呼ぶ。
	Fini Range
	// TLS のテンプレート（初めの値の部分）。
	Tls Range
	// TLS のブロックの全体。テンプレートの後ろは 0。0 は TLS なし。
	TlsBytes uint64
	TlsAlign uint64
	// 巻き戻しの索引（docs/nos.md の struct nos_unwind の並び）。
	UnwindIndex Range
	// CFI の CIE と FDE。
	Unwind Range
	// 静的な TLS（起動の集合）：TLS のブロックの、スレッドポインターからの差（0 以下）。ほかは 0。
	TlsOffset int64
	// 動的な TLS（起動の後に読み込んだイメージ）：プロセスの中の番号。ほかは 0。
	TlsNumber uint32
	Flags ImageFlags
}

// Image の最初の版の大きさ。
const ImageFirstBytes = 144

var _ = [1]struct{}{}[unsafe.Sizeof(Image{})-144]
var _ = [1]struct{}{}[unsafe.Offsetof(Image{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(Image{}.Base)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(Image{}.Span)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(Image{}.Entry)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(Image{}.Init)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(Image{}.Fini)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(Image{}.Tls)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(Image{}.TlsBytes)-80]
var _ = [1]struct{}{}[unsafe.Offsetof(Image{}.TlsAlign)-88]
var _ = [1]struct{}{}[unsafe.Offsetof(Image{}.UnwindIndex)-96]
var _ = [1]struct{}{}[unsafe.Offsetof(Image{}.Unwind)-112]
var _ = [1]struct{}{}[unsafe.Offsetof(Image{}.TlsOffset)-128]
var _ = [1]struct{}{}[unsafe.Offsetof(Image{}.TlsNumber)-136]
var _ = [1]struct{}{}[unsafe.Offsetof(Image{}.Flags)-140]

// 結び付けの失敗のわけ。
type LinkReason uint32

const (
	// 要求を満たすプロバイダーが無い。
	LinkReasonProvider LinkReason = 1
	// 提供者の minor が要求に足りない。
	LinkReasonVersion LinkReason = 2
	// 強いインポートのエクスポートが無いか、その since が要求の minor より新しい。
	LinkReasonSymbol LinkReason = 3
	// プロバイダーの依存に輪がある。
	LinkReasonCycle LinkReason = 4
	// SINGLE のイメージを文書で名指したか、SINGLE の組の表の項が食い違う。
	LinkReasonSingle LinkReason = 5
	// 置き換えの項が置き換えられるエクスポートを指さない。
	LinkReasonReplacement LinkReason = 6
	// nocturne.abi を要求できないイメージが要求した。
	LinkReasonAbi LinkReason = 7
	// 文書の種類が読み込みに合わないか、イメージが壊れている。
	LinkReasonKind LinkReason = 8
	// プログラムが提供する名前と major を、ほかのイメージも提供する。
	LinkReasonConflict LinkReason = 9
	// 起動の集合にプロセスのランタイムがちょうど一つないか、二つ目を読み込んだ。
	LinkReasonRuntime LinkReason = 10
)

// 結び付けの失敗。
type LinkFailure struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Reason LinkReason
	Major uint32
	Minor uint32
	Reserved1 uint32
	// 要求を持っていたイメージの文書の名前。
	Image [128]byte
	// 足りないプロバイダー。
	Provider [128]byte
	// 足りないシンボル（symbol のほかは空）。
	Symbol [256]byte
}

// LinkFailure の最初の版の大きさ。
const LinkFailureFirstBytes = 536

var _ = [1]struct{}{}[unsafe.Sizeof(LinkFailure{})-536]
var _ = [1]struct{}{}[unsafe.Offsetof(LinkFailure{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(LinkFailure{}.Reason)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(LinkFailure{}.Major)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(LinkFailure{}.Minor)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(LinkFailure{}.Reserved1)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(LinkFailure{}.Image)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(LinkFailure{}.Provider)-152]
var _ = [1]struct{}{}[unsafe.Offsetof(LinkFailure{}.Symbol)-280]

// 結び付けの表を重ねる下の表。
type BindingUnder uint32

const (
	// 呼ぶ側のプロセスの表。
	BindingUnderProcess BindingUnder = 0
	// 今の既定の表。
	BindingUnderDefault BindingUnder = 1
)

// 装置の種類。
type InputKind uint32

const (
	InputKindKeyboard InputKind = 1 << 0
	// マウスなど、相対の動きと絶対の位置の指。
	InputKindPointer InputKind = 1 << 1
	// 接触板：指の動きを指の動きと滑りに直して窓へ渡す。
	InputKindTouchpad InputKind = 1 << 3
	InputKindTouchscreen InputKind = 1 << 4
	InputKindPen InputKind = 1 << 5
)

// 装置の能力。
type InputAbility uint32

const (
	// 縦の wheel。
	InputAbilityWheel InputAbility = 1 << 0
	// 横の wheel。
	InputAbilityHorizontalWheel InputAbility = 1 << 1
	// wheel が刻みの一部を出す（HID の Resolution Multiplier）。
	InputAbilityWheelFine InputAbility = 1 << 2
	InputAbilityPressure InputAbility = 1 << 3
	InputAbilityTilt InputAbility = 1 << 4
	InputAbilityTwist InputAbility = 1 << 5
	// ペンが面に触れる前の位置を出す。
	InputAbilityHover InputAbility = 1 << 6
	InputAbilityEraser InputAbility = 1 << 7
	// 位置が絶対（タブレット、仮想の指）。
	InputAbilityAbsolute InputAbility = 1 << 8
	// Caps Lock などの光がある。
	InputAbilityLights InputAbility = 1 << 9
)

// つながっている入力の装置一つ。数の欄の 0 は「分からない」。
type InputDevice struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 装置の番号。つながっている間は変わらず、窓の事象の device と同じ。
	Device uint32
	Kinds InputKind
	Abilities InputAbility
	Vendor uint32
	Product uint32
	// 相対の動きの解像度。
	CountsPerInchX uint32
	CountsPerInchY uint32
	// 面の物理の大きさ（μm）。
	SurfaceUmX uint32
	SurfaceUmY uint32
	// 同時に出す接触の数。接触を出さない装置は 0。
	ContactsMax uint32
	// 装置が申告した報告の最大の頻度。
	ReportsPerSecond uint32
	Reserved1 uint32
	// 識別子。設定の装置ごとの記録と同じ語（USB は "usb:vvvv:pppp:xxxxxxxx:i"、I2C の HID は "acpi:<_HID>:<_UID>"）。
	Id unsafe.Pointer
	IdBytes uint64
	// 装置が名乗る名前。無ければ空。
	Name unsafe.Pointer
	NameBytes uint64
}

// SetId は id に v を置く。s は v より長く生きない。
func (s *InputDevice) SetId(v string) {
	s.Id = unsafe.Pointer(unsafe.StringData(v))
	s.IdBytes = uint64(len(v))
}

// IdString は id を写した文字列。
func (s *InputDevice) IdString() string {
	return string(unsafe.Slice((*byte)(s.Id), s.IdBytes))
}

// SetName は name に v を置く。s は v より長く生きない。
func (s *InputDevice) SetName(v string) {
	s.Name = unsafe.Pointer(unsafe.StringData(v))
	s.NameBytes = uint64(len(v))
}

// NameString は name を写した文字列。
func (s *InputDevice) NameString() string {
	return string(unsafe.Slice((*byte)(s.Name), s.NameBytes))
}

// InputDevice の最初の版の大きさ。
const InputDeviceFirstBytes = 88

var _ = [1]struct{}{}[unsafe.Sizeof(InputDevice{})-88]
var _ = [1]struct{}{}[unsafe.Offsetof(InputDevice{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(InputDevice{}.Device)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(InputDevice{}.Kinds)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(InputDevice{}.Abilities)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(InputDevice{}.Vendor)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(InputDevice{}.Product)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(InputDevice{}.CountsPerInchX)-28]
var _ = [1]struct{}{}[unsafe.Offsetof(InputDevice{}.CountsPerInchY)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(InputDevice{}.SurfaceUmX)-36]
var _ = [1]struct{}{}[unsafe.Offsetof(InputDevice{}.SurfaceUmY)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(InputDevice{}.ContactsMax)-44]
var _ = [1]struct{}{}[unsafe.Offsetof(InputDevice{}.ReportsPerSecond)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(InputDevice{}.Reserved1)-52]
var _ = [1]struct{}{}[unsafe.Offsetof(InputDevice{}.Id)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(InputDevice{}.Name)-72]

// 装置の一覧のスナップショット。項の文はこのオブジェクトの中を指し、放すまで有効。
//
// input_device_list_release が解放する。0 は無い。
type InputDeviceList uintptr

// 文の言葉と Intl の言語。
type Language uint32

const (
	LanguageJapanese Language = 0
	LanguageEnglish Language = 1
)

// 地域：日付の順、時刻の形、数の区切り、通貨の既定。
type Region uint32

const (
	RegionJapan Region = 0
	RegionUs Region = 1
	RegionUk Region = 2
)

// 日付の順。of_region は地域に従う（設定の値だけ。locale の date_order は解いた値）。
type DateOrder uint32

const (
	DateOrderOfRegion DateOrder = 0
	DateOrderYmd DateOrder = 1
	DateOrderMdy DateOrder = 2
	DateOrderDmy DateOrder = 3
)

// 今の言語と書式。
type Locale struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Language Language
	Region Region
	// ymd、mdy、dmy のどれか。
	DateOrder DateOrder
	// 時刻を 12 時間の形で書く。
	Clock12 uint8
	// 小数点の ASCII の文字。
	Point uint8
	// 桁の区切りの ASCII の文字。
	Group uint8
	ReservedPad uint8
	// BCP 47 の言語のタグ："ja"、"en-US"、"en-GB"、"en"。ライブラリーの中の文字で、プロセスの終わりまで有効。
	Tag unsafe.Pointer
	TagBytes uint64
}

// SetTag は tag に v を置く。s は v より長く生きない。
func (s *Locale) SetTag(v string) {
	s.Tag = unsafe.Pointer(unsafe.StringData(v))
	s.TagBytes = uint64(len(v))
}

// TagString は tag を写した文字列。
func (s *Locale) TagString() string {
	return string(unsafe.Slice((*byte)(s.Tag), s.TagBytes))
}

// Locale の最初の版の大きさ。
const LocaleFirstBytes = 40

var _ = [1]struct{}{}[unsafe.Sizeof(Locale{})-40]
var _ = [1]struct{}{}[unsafe.Offsetof(Locale{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(Locale{}.Language)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(Locale{}.Region)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(Locale{}.DateOrder)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(Locale{}.Clock12)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(Locale{}.Point)-21]
var _ = [1]struct{}{}[unsafe.Offsetof(Locale{}.Group)-22]
var _ = [1]struct{}{}[unsafe.Offsetof(Locale{}.ReservedPad)-23]
var _ = [1]struct{}{}[unsafe.Offsetof(Locale{}.Tag)-24]

// 書式に渡す日付と時刻（地方時）。
type CalendarTime struct {
	// 年（2026 なら 2026）。
	Year int32
	// 1〜12。
	Month uint32
	// 1〜31。
	Day uint32
	// 0（日曜）〜6。
	Weekday uint32
	Hour uint32
	Minute uint32
	Second uint32
	Reserved uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(CalendarTime{})-32]
var _ = [1]struct{}{}[unsafe.Offsetof(CalendarTime{}.Month)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(CalendarTime{}.Day)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(CalendarTime{}.Weekday)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(CalendarTime{}.Hour)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(CalendarTime{}.Minute)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(CalendarTime{}.Second)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(CalendarTime{}.Reserved)-28]

// 機械の今。
type Machine struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 記憶の全体と空き（byte）。
	TotalMemory uint64
	FreeMemory uint64
	// カーネルのヒープが使う byte。
	HeapUsed uint64
	// 単調時計（ns）。
	UptimeNs uint64
	// スレッドの数。
	Tasks uint32
	// 起動の画面の大きさ。
	ScreenWidth uint32
	ScreenHeight uint32
	Reserved1 uint32
	// CPU の名前。
	Cpu [64]byte
	// 系の名前と版。
	Os [64]byte
}

// Machine の最初の版の大きさ。
const MachineFirstBytes = 184

var _ = [1]struct{}{}[unsafe.Sizeof(Machine{})-184]
var _ = [1]struct{}{}[unsafe.Offsetof(Machine{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(Machine{}.TotalMemory)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(Machine{}.FreeMemory)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(Machine{}.HeapUsed)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(Machine{}.UptimeNs)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(Machine{}.Tasks)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(Machine{}.ScreenWidth)-44]
var _ = [1]struct{}{}[unsafe.Offsetof(Machine{}.ScreenHeight)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(Machine{}.Reserved1)-52]
var _ = [1]struct{}{}[unsafe.Offsetof(Machine{}.Cpu)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(Machine{}.Os)-120]

// CPU の数。
type Processors struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// ファームウェアが挙げる CPU。CPU の番号（cpu_index）はこれより小さい。
	Detected uint32
	// 動いている CPU。
	Online uint32
	// アプリのスレッドを走らせる CPU（動いている全部）。
	Scheduler uint32
	Reserved1 uint32
}

// Processors の最初の版の大きさ。
const ProcessorsFirstBytes = 24

var _ = [1]struct{}{}[unsafe.Sizeof(Processors{})-24]
var _ = [1]struct{}{}[unsafe.Offsetof(Processors{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(Processors{}.Detected)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(Processors{}.Online)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(Processors{}.Scheduler)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(Processors{}.Reserved1)-20]

// 頁の大きさ（byte）：予約、commit、共有のページ、コードの領域の単位。
const PageBytes uint32 = 4096

// 頁の触れ方。
type MemoryAccess uint32

const (
	MemoryAccessRead MemoryAccess = 1
	MemoryAccessReadWrite MemoryAccess = 2
	// 触れられない：番地だけの予約か、commit したまま触れさせない頁。
	MemoryAccessNone MemoryAccess = 4
)

// memory_reserve の選び。
type MemoryReserveOptions uint32

const (
	// 頁ごとの書き込みの記録を持つ（memory_written）。
	MemoryReserveOptionsWriteRecord MemoryReserveOptions = 1 << 0
)

// memory_written の選び。
type MemoryWrittenOptions uint32

const (
	// 読んだ範囲の記録を消す。
	MemoryWrittenOptionsReset MemoryWrittenOptions = 1 << 0
)

// コードの領域の区画の種類。プロセスのマップはどれも、書けて実行できることが無い。
type CodeKind uint32

const (
	// 読みと実行。
	CodeKindText CodeKind = 1
	// 読みだけ。表はここに置く。
	CodeKindConstant CodeKind = 2
	// 読み書き（実行しない）。
	CodeKindData CodeKind = 3
)

// コードの領域に入れる区画：領域の中の offset（頁の倍数）から bytes（頁へ切り上げる）を、番地 content の頭の
// content_bytes byte で埋め、残りを 0 にする。
type CodeSegment struct {
	Offset uint64
	Bytes uint64
	Content uint64
	ContentBytes uint64
	Kind CodeKind
	Reserved uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(CodeSegment{})-40]
var _ = [1]struct{}{}[unsafe.Offsetof(CodeSegment{}.Bytes)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(CodeSegment{}.Content)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(CodeSegment{}.ContentBytes)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(CodeSegment{}.Kind)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(CodeSegment{}.Reserved)-36]

// 同じ入れの constant の区画の中の [offset, offset + bytes) にある表。bytes が 0 なら表は無い。
type CodeTable struct {
	Offset uint64
	Bytes uint64
}

var _ = [1]struct{}{}[unsafe.Sizeof(CodeTable{})-16]
var _ = [1]struct{}{}[unsafe.Offsetof(CodeTable{}.Bytes)-8]

// 名の表（code_tables の names）の一項：入れた後の番地の範囲 [start, start + bytes)（同じ入れの text の区画の中）と、
// 名の文字の表の頭からの [text, text + text_bytes) の UTF-8。
type CodeName struct {
	Start uint64
	Bytes uint64
	Text uint64
	TextBytes uint64
}

var _ = [1]struct{}{}[unsafe.Sizeof(CodeName{})-32]
var _ = [1]struct{}{}[unsafe.Offsetof(CodeName{}.Bytes)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(CodeName{}.Text)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(CodeName{}.TextBytes)-24]

// コードの入れに添える表（docs/nocturne-native-abi.md の §7）。
type CodeTables struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 起きると分かっている fault：命令の番地と再開先の番地の組の昇順の並び。
	Faults CodeTable
	// DWARF の CFI（CIE と FDE の並び）。プロセスが巻き戻しに登録する。
	Unwind CodeTable
	// 関数の入口の番地（u64）の昇順の並び。
	Entries CodeTable
	// 関数の名：code_name の並び（start の昇順で重ならない）。
	Names CodeTable
	// 名の文字。
	Text CodeTable
}

// CodeTables の最初の版の大きさ。
const CodeTablesFirstBytes = 88

var _ = [1]struct{}{}[unsafe.Sizeof(CodeTables{})-88]
var _ = [1]struct{}{}[unsafe.Offsetof(CodeTables{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(CodeTables{}.Faults)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(CodeTables{}.Unwind)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(CodeTables{}.Entries)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(CodeTables{}.Names)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(CodeTables{}.Text)-72]

// 住所の文字の一番長いもの（zone の付いた IPv6）の byte の数。
const NetIpTextMax uint32 = 63

// 住所の family。
type NetFamily uint8

const (
	// 住所が無い。socket の local では「両方の family の全部の住所」。
	NetFamilyAny NetFamily = 0
	NetFamilyIpv4 NetFamily = 4
	NetFamilyIpv6 NetFamily = 6
)

// IP の住所。bytes は網の byte 順で、IPv4 は先の 4 byte（残りは 0）。範囲のある IPv6 の住所（link-local の単一の宛先と、
// link の範囲の multicast：RFC 4291 の 2.5.6 と 2.7）は zone に adapter の id を持ち（RFC 4007 の 6）、ほかの住所の
// zone は 0。
type NetIp struct {
	Family NetFamily
	Reserved [3]uint8
	Zone uint32
	Bytes [16]uint8
}

var _ = [1]struct{}{}[unsafe.Sizeof(NetIp{})-24]
var _ = [1]struct{}{}[unsafe.Offsetof(NetIp{}.Reserved)-1]
var _ = [1]struct{}{}[unsafe.Offsetof(NetIp{}.Zone)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(NetIp{}.Bytes)-8]

// 住所と port（この機械の byte 順）。
type NetEndpoint struct {
	Ip NetIp
	Port uint16
	Reserved uint16
	Reserved2 uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(NetEndpoint{})-32]
var _ = [1]struct{}{}[unsafe.Offsetof(NetEndpoint{}.Port)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(NetEndpoint{}.Reserved)-26]
var _ = [1]struct{}{}[unsafe.Offsetof(NetEndpoint{}.Reserved2)-28]

// 住所と経路と DNS の server の出どころ。
type NetOrigin uint8

const (
	// 網の核：loopback と IPv6 の link-local（RFC 4862 の 5.3）。
	NetOriginLink NetOrigin = 0
	// 利用者が決めた固定のもの（サービス network が入れる）。
	NetOriginManual NetOrigin = 1
	// DHCPv4（RFC 2131）の答え（サービス network が入れる）。
	NetOriginDhcp NetOrigin = 2
	// 網の核：RA の接頭辞からの住所（RFC 4862 の 5.5.3）。
	NetOriginSlaac NetOrigin = 3
	// 網の核：一時の住所（RFC 8981）。
	NetOriginTemporary NetOrigin = 4
	// 網の核：RA の経路、接頭辞、RDNSS。
	NetOriginRa NetOrigin = 5
)

// adapter の今。
type NetAdapterFlags uint32

const (
	// 装置がある。
	NetAdapterFlagsPresent NetAdapterFlags = 1 << 0
	// link が上がっている。
	NetAdapterFlagsLink NetAdapterFlags = 1 << 1
	// この機械の中だけの adapter（127.0.0.0/8、::1）。
	NetAdapterFlagsLoopback NetAdapterFlags = 1 << 2
	// IPv6 が動いている。
	NetAdapterFlagsIpv6 NetAdapterFlags = 1 << 3
	// link の上の router が RA で M を言った：住所が DHCPv6 で得られる（RFC 4861 の 4.2）。
	NetAdapterFlagsRaManaged NetAdapterFlags = 1 << 4
	// RA の O：住所のほかの設定（DNS など）が DHCPv6 で得られる。
	NetAdapterFlagsRaOther NetAdapterFlags = 1 << 5
)

// adapter。id は起動の間保たれ、装置が去っても present の落ちた記録が残る。id は 1 から、loopback は 1。
type NetAdapter struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Id uint32
	Flags NetAdapterFlags
	// Ethernet の局の番地。loopback は 0。
	Mac [6]uint8
	Reserved1 uint16
	// 今の IP の MTU（link の頭を除く）。
	Mtu uint32
	// 装置が受けられる最大。
	MtuMax uint32
	// link の速さ（bit/s）。0 は知らない。
	Speed uint64
	TxQueues uint32
	RxQueues uint32
	// 実装の名と番号（"<実装の名>.0"）。
	Name [32]byte
	// 装置の場所（"pci 0000:03:00.0"）。
	Location [48]byte
}

// NetAdapter の最初の版の大きさ。
const NetAdapterFirstBytes = 128

var _ = [1]struct{}{}[unsafe.Sizeof(NetAdapter{})-128]
var _ = [1]struct{}{}[unsafe.Offsetof(NetAdapter{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(NetAdapter{}.Id)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(NetAdapter{}.Flags)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(NetAdapter{}.Mac)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(NetAdapter{}.Reserved1)-22]
var _ = [1]struct{}{}[unsafe.Offsetof(NetAdapter{}.Mtu)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(NetAdapter{}.MtuMax)-28]
var _ = [1]struct{}{}[unsafe.Offsetof(NetAdapter{}.Speed)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(NetAdapter{}.TxQueues)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(NetAdapter{}.RxQueues)-44]
var _ = [1]struct{}{}[unsafe.Offsetof(NetAdapter{}.Name)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(NetAdapter{}.Location)-80]

// adapter の数。起動からの累積で、減らない。
type NetStats struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	RxFrames uint64
	RxBytes uint64
	RxMulticast uint64
	RxDropped uint64
	RxErrors uint64
	TxFrames uint64
	TxBytes uint64
	TxDropped uint64
	TxErrors uint64
}

// NetStats の最初の版の大きさ。
const NetStatsFirstBytes = 80

var _ = [1]struct{}{}[unsafe.Sizeof(NetStats{})-80]
var _ = [1]struct{}{}[unsafe.Offsetof(NetStats{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(NetStats{}.RxFrames)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(NetStats{}.RxBytes)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(NetStats{}.RxMulticast)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(NetStats{}.RxDropped)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(NetStats{}.RxErrors)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(NetStats{}.TxFrames)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(NetStats{}.TxBytes)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(NetStats{}.TxDropped)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(NetStats{}.TxErrors)-72]

// 住所の状態（RFC 4862 の 2）。
type NetAddressState uint8

const (
	// 重なりを確かめている（IPv6 は DAD、IPv4 は RFC 5227 の probe）。送りの元にも受けの宛先にも使わない。
	NetAddressStateTentative NetAddressState = 0
	NetAddressStatePreferred NetAddressState = 1
	// 新しい接続の元にしない（RFC 4862 の 5.5.4）。
	NetAddressStateDeprecated NetAddressState = 2
	// 重なりが見つかった。使わない。
	NetAddressStateDuplicate NetAddressState = 3
)

// 住所の表の一つ。
type NetAddress struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Adapter uint32
	// 接頭辞の bit の数（on-link の網）。
	Prefix uint8
	State NetAddressState
	Origin NetOrigin
	Reserved1 uint8
	Ip NetIp
	// 単調時計の ns。clock_never は期限なし。
	PreferredUntil uint64
	// 過ぎたら消える。
	ValidUntil uint64
}

// NetAddress の最初の版の大きさ。
const NetAddressFirstBytes = 56

var _ = [1]struct{}{}[unsafe.Sizeof(NetAddress{})-56]
var _ = [1]struct{}{}[unsafe.Offsetof(NetAddress{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(NetAddress{}.Adapter)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(NetAddress{}.Prefix)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(NetAddress{}.State)-13]
var _ = [1]struct{}{}[unsafe.Offsetof(NetAddress{}.Origin)-14]
var _ = [1]struct{}{}[unsafe.Offsetof(NetAddress{}.Reserved1)-15]
var _ = [1]struct{}{}[unsafe.Offsetof(NetAddress{}.Ip)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(NetAddress{}.PreferredUntil)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(NetAddress{}.ValidUntil)-48]

// 経路の表の一つ。宛先に合う経路のうち、接頭辞の一番長いもの、その中で metric の一番小さいものが使われる。
type NetRoute struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 宛先の網。接頭辞の外の bit は 0。
	Destination NetIp
	// 次の router。family が any なら宛先は link の上。
	Gateway NetIp
	Adapter uint32
	Metric uint32
	Prefix uint8
	Origin NetOrigin
	Reserved1 [2]uint8
	// 経路の MTU（RA の MTU の項、Path MTU の知らせ）。0 は adapter の MTU。
	Mtu uint32
	ValidUntil uint64
}

// NetRoute の最初の版の大きさ。
const NetRouteFirstBytes = 80

var _ = [1]struct{}{}[unsafe.Sizeof(NetRoute{})-80]
var _ = [1]struct{}{}[unsafe.Offsetof(NetRoute{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(NetRoute{}.Destination)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(NetRoute{}.Gateway)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(NetRoute{}.Adapter)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(NetRoute{}.Metric)-60]
var _ = [1]struct{}{}[unsafe.Offsetof(NetRoute{}.Prefix)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(NetRoute{}.Origin)-65]
var _ = [1]struct{}{}[unsafe.Offsetof(NetRoute{}.Reserved1)-66]
var _ = [1]struct{}{}[unsafe.Offsetof(NetRoute{}.Mtu)-68]
var _ = [1]struct{}{}[unsafe.Offsetof(NetRoute{}.ValidUntil)-72]

// 近隣の状態（ARP、RFC 826。NDP、RFC 4861 の 7.3.2）。
type NetNeighborState uint8

const (
	// 尋ねている。
	NetNeighborStateIncomplete NetNeighborState = 0
	NetNeighborStateReachable NetNeighborState = 1
	NetNeighborStateStale NetNeighborState = 2
	NetNeighborStateDelay NetNeighborState = 3
	NetNeighborStateProbe NetNeighborState = 4
)

// 近隣の表の一つ。
type NetNeighbor struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Adapter uint32
	State NetNeighborState
	// IPv6：相手が router と言った（NA の R、RFC 4861 の 4.4）。
	Router uint8
	Mac [6]uint8
	Ip NetIp
	Reserved1 uint32
}

// NetNeighbor の最初の版の大きさ。
const NetNeighborFirstBytes = 48

var _ = [1]struct{}{}[unsafe.Sizeof(NetNeighbor{})-48]
var _ = [1]struct{}{}[unsafe.Offsetof(NetNeighbor{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(NetNeighbor{}.Adapter)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(NetNeighbor{}.State)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(NetNeighbor{}.Router)-13]
var _ = [1]struct{}{}[unsafe.Offsetof(NetNeighbor{}.Mac)-14]
var _ = [1]struct{}{}[unsafe.Offsetof(NetNeighbor{}.Ip)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(NetNeighbor{}.Reserved1)-44]

// 名前引きが聞く recursive の DNS の server。並びは manual、dhcp、ra の順（RFC 8106 の 5.3.1）、同じ出どころの中は
// 着いた順。
type NetDnsServer struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Adapter uint32
	Origin NetOrigin
	Reserved1 [3]uint8
	Ip NetIp
	ValidUntil uint64
}

// NetDnsServer の最初の版の大きさ。
const NetDnsServerFirstBytes = 48

var _ = [1]struct{}{}[unsafe.Sizeof(NetDnsServer{})-48]
var _ = [1]struct{}{}[unsafe.Offsetof(NetDnsServer{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(NetDnsServer{}.Adapter)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(NetDnsServer{}.Origin)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(NetDnsServer{}.Reserved1)-13]
var _ = [1]struct{}{}[unsafe.Offsetof(NetDnsServer{}.Ip)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(NetDnsServer{}.ValidUntil)-40]

// 送りの元の選び（net_source）。
type NetSourceFlags uint32

const (
	// 一時の住所より公の住所を好む（RFC 6724 の Rule 7 を逆にする）。
	NetSourceFlagsPublic NetSourceFlags = 1 << 0
)

// UDP の socket。
type Udp int32

const (
	// datagram か誤りの知らせが待っている。
	UdpReceivable uint32 = 1
	// 送りが入る。
	UdpSendable uint32 = 2
)

// TCP の接続か listener。
type Tcp int32

const (
	// 受けるバイト、相手の終わり、受ける接続がある。接続が終わった時も立つ。
	TcpReceivable uint32 = 1
	// 送りが入る。接続が立った。
	TcpSendable uint32 = 2
	// 接続が終わった。
	TcpClosed uint32 = 4
)

// ICMP の echo（RFC 792、RFC 4443 の 4.1）の socket。identifier はカーネルが socket ごとに決める。
type Echo int32

const (
	// 答えが待っている。
	EchoReceivable uint32 = 1
	// 送りが入る。
	EchoSendable uint32 = 2
)

// udp_receive が受けた記録：datagram か、送った datagram への誤りの知らせ（ICMP の誤りか、宛先の近隣の番地を解決
// できずに落とした datagram）。
type UdpReceived struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// datagram の元。知らせは送った datagram の宛先。
	From NetEndpoint
	// datagram の宛先だった住所（multicast と broadcast もありうる）。知らせは送った datagram の元の住所。
	To NetIp
	// 着いた adapter。
	Adapter uint32
	// 0 は datagram。知らせはその結果コードの負の値：unreachable、connection_refused、unsupported（宛先が UDP を
	// 持たない）、denied（管理の上の禁止）、timeout（hop の数か組み直しの時間切れ）、protocol（頭の引数の誤り）、
	// too_large（道の MTU が mtu まで下がった）。
	Result int32
	// datagram の長さ（知らせは含めた元の data の長さ）。data の容量より長ければ入った分だけ書いた。
	Length uint64
	// result が too_large の知らせの道の MTU（IP の頭を含む byte）。ほかは 0。
	Mtu uint32
	Reserved1 uint32
}

// UdpReceived の最初の版の大きさ。
const UdpReceivedFirstBytes = 88

var _ = [1]struct{}{}[unsafe.Sizeof(UdpReceived{})-88]
var _ = [1]struct{}{}[unsafe.Offsetof(UdpReceived{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(UdpReceived{}.From)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(UdpReceived{}.To)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(UdpReceived{}.Adapter)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(UdpReceived{}.Result)-68]
var _ = [1]struct{}{}[unsafe.Offsetof(UdpReceived{}.Length)-72]
var _ = [1]struct{}{}[unsafe.Offsetof(UdpReceived{}.Mtu)-80]
var _ = [1]struct{}{}[unsafe.Offsetof(UdpReceived{}.Reserved1)-84]

// TCP の接続の状態（RFC 9293）。
type TcpState uint32

const (
	TcpStateListen TcpState = 0
	TcpStateSynSent TcpState = 1
	TcpStateSynReceived TcpState = 2
	TcpStateEstablished TcpState = 3
	TcpStateFinWait1 TcpState = 4
	TcpStateFinWait2 TcpState = 5
	TcpStateCloseWait TcpState = 6
	TcpStateClosing TcpState = 7
	TcpStateLastAck TcpState = 8
	TcpStateTimeWait TcpState = 9
	TcpStateClosed TcpState = 10
)

// TCP の接続の今。
type TcpStatus struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	State TcpState
	// closed：0 は順に閉じた。負の結果コードは終わったわけ。
	Result int32
	// 送る segment の payload の上限。
	Mss uint32
	// 輻輳の窓（byte）。
	Cwnd uint32
	// 相手の受けの窓（byte）。
	SendWindow uint32
	// 同じ segment を R1（3 回）送り直して答えが無い（RFC 9293 の 3.8.3 の (e)）。
	Stalled uint32
	// RFC 6298 の SRTT。
	SrttNs uint64
	// RFC 6298 の RTTVAR。
	RttvarNs uint64
	// 送りの輪にあり、まだ送っていない byte。
	Unsent uint64
	// 送って確かめの来ていない byte。
	InFlight uint64
	// 受けの輪にあり、まだ読まれていない byte。
	Readable uint64
	// 送り直した segment の数。
	Retransmits uint64
}

// TcpStatus の最初の版の大きさ。
const TcpStatusFirstBytes = 80

var _ = [1]struct{}{}[unsafe.Sizeof(TcpStatus{})-80]
var _ = [1]struct{}{}[unsafe.Offsetof(TcpStatus{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(TcpStatus{}.State)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(TcpStatus{}.Result)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(TcpStatus{}.Mss)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(TcpStatus{}.Cwnd)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(TcpStatus{}.SendWindow)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(TcpStatus{}.Stalled)-28]
var _ = [1]struct{}{}[unsafe.Offsetof(TcpStatus{}.SrttNs)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(TcpStatus{}.RttvarNs)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(TcpStatus{}.Unsent)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(TcpStatus{}.InFlight)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(TcpStatus{}.Readable)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(TcpStatus{}.Retransmits)-72]

// TCP の選び（tcp_configure）。keep-alive は RFC 9293 の 3.8.4：送ったものが全部確かめられ、何も受けず keepalive_idle の
// ns が過ぎると探りを送る。答えの無い探りは、keepalive_interval が 0 なら接続の RTO（RFC 6298）を倍にしながら、0 で
// なければその ns ごとに送り直す。keepalive_probes が 0 なら give_up が過ぎて二つ以上の探りに答えが無ければ、0 で
// なければその数（2 から）の探りに答えが無ければ timeout で終わる。give_up は RFC 9293 の 3.8.3 の R2：同じ segment を
// 送り直し続けてこの ns が過ぎると timeout で終わる（clock_never は終えない）。send_bytes と receive_bytes は輪の
// 大きさで、0 は変えない。受けの輪は小さくならず、写した受けの輪の大きさは変わらない。listener の選びは受けた接続の
// 初めの値。
type TcpOptions struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	KeepaliveIdle uint64
	KeepaliveInterval uint64
	GiveUp uint64
	KeepaliveProbes uint32
	KeepaliveOn uint32
	// RFC 9293 の 3.7.4 の Nagle を使わない。
	NoDelay uint32
	Reserved1 uint32
	SendBytes uint64
	ReceiveBytes uint64
}

// TcpOptions の最初の版の大きさ。
const TcpOptionsFirstBytes = 64

var _ = [1]struct{}{}[unsafe.Sizeof(TcpOptions{})-64]
var _ = [1]struct{}{}[unsafe.Offsetof(TcpOptions{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(TcpOptions{}.KeepaliveIdle)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(TcpOptions{}.KeepaliveInterval)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(TcpOptions{}.GiveUp)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(TcpOptions{}.KeepaliveProbes)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(TcpOptions{}.KeepaliveOn)-36]
var _ = [1]struct{}{}[unsafe.Offsetof(TcpOptions{}.NoDelay)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(TcpOptions{}.Reserved1)-44]
var _ = [1]struct{}{}[unsafe.Offsetof(TcpOptions{}.SendBytes)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(TcpOptions{}.ReceiveBytes)-56]

// keepalive_idle の初めの値（RFC 9293 の MUST-28 の 2 時間）。
const TcpKeepaliveStartIdle uint64 = 7200000000000

// give_up の初めの値（RFC 9293 の SHLD-11 の 100 秒）。
const TcpGiveUpStart uint64 = 100000000000

// TCP の送りの旗。
type TcpSendFlags uint32

const (
	// まだ続く：小さな segment を出さずに次の送りを待つ。
	TcpSendFlagsMore TcpSendFlags = 1 << 0
)

// echo の答え。
type EchoReply struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Peer NetIp
	Sequence uint16
	HopLimit uint8
	Reserved1 uint8
	Reserved2 uint32
}

// EchoReply の最初の版の大きさ。
const EchoReplyFirstBytes = 40

var _ = [1]struct{}{}[unsafe.Sizeof(EchoReply{})-40]
var _ = [1]struct{}{}[unsafe.Offsetof(EchoReply{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(EchoReply{}.Peer)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(EchoReply{}.Sequence)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(EchoReply{}.HopLimit)-34]
var _ = [1]struct{}{}[unsafe.Offsetof(EchoReply{}.Reserved1)-35]
var _ = [1]struct{}{}[unsafe.Offsetof(EchoReply{}.Reserved2)-36]

// 写した受けの輪。位置は減らない u64 で、位置 p の byte は address + p % bytes にあり、そこから bytes byte は一続きに
// 読める（写しは 2 * bytes）。consumed から produced の前までが読める。
type NetRing struct {
	Address uint64
	Bytes uint64
	Consumed uint64
	Produced uint64
}

var _ = [1]struct{}{}[unsafe.Sizeof(NetRing{})-32]
var _ = [1]struct{}{}[unsafe.Offsetof(NetRing{}.Bytes)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(NetRing{}.Consumed)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(NetRing{}.Produced)-24]

// UDP の写した輪の一つの記録（udp_ring_read）。
type UdpRingRecord struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// datagram の元。知らせは送った datagram の宛先。
	From NetEndpoint
	// datagram の宛先だった住所。知らせは送った datagram の元の住所。
	To NetIp
	// 着いた adapter。
	Adapter uint32
	// data の長さ。
	Length uint32
	// 0 は datagram。負の結果コードは誤りの知らせ（udp_received の result と同じ）。
	Result int32
	// result が too_large の知らせの道の MTU。ほかは 0。
	Mtu uint32
	// data の番地（輪の写しの中）。
	Data uint64
	// 次の記録の位置。
	Next uint64
}

// UdpRingRecord の最初の版の大きさ。
const UdpRingRecordFirstBytes = 96

var _ = [1]struct{}{}[unsafe.Sizeof(UdpRingRecord{})-96]
var _ = [1]struct{}{}[unsafe.Offsetof(UdpRingRecord{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(UdpRingRecord{}.From)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(UdpRingRecord{}.To)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(UdpRingRecord{}.Adapter)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(UdpRingRecord{}.Length)-68]
var _ = [1]struct{}{}[unsafe.Offsetof(UdpRingRecord{}.Result)-72]
var _ = [1]struct{}{}[unsafe.Offsetof(UdpRingRecord{}.Mtu)-76]
var _ = [1]struct{}{}[unsafe.Offsetof(UdpRingRecord{}.Data)-80]
var _ = [1]struct{}{}[unsafe.Offsetof(UdpRingRecord{}.Next)-88]

// net_connect の経過。
type NetConnectInfo struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// つないだ宛先。
	Peer NetIp
	// 名前が引いた宛先の数。
	Candidates uint32
	// 試した宛先の数。
	Attempts uint32
	// 名前引きを始めた時（単調時計の ns）。
	LookupStart uint64
	// 名前引きが済んだか、最初の宛先を試した時。
	LookupEnd uint64
	// 最初の宛先を試した時。
	ConnectStart uint64
}

// NetConnectInfo の最初の版の大きさ。
const NetConnectInfoFirstBytes = 64

var _ = [1]struct{}{}[unsafe.Sizeof(NetConnectInfo{})-64]
var _ = [1]struct{}{}[unsafe.Offsetof(NetConnectInfo{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(NetConnectInfo{}.Peer)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(NetConnectInfo{}.Candidates)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(NetConnectInfo{}.Attempts)-36]
var _ = [1]struct{}{}[unsafe.Offsetof(NetConnectInfo{}.LookupStart)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(NetConnectInfo{}.LookupEnd)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(NetConnectInfo{}.ConnectStart)-56]

// 範囲。
type PackagesScope uint32

const (
	// 呼ぶ側の利用者の世代。
	PackagesScopeUser PackagesScope = 1
	// マシンの世代（変えるのは管理者の級以上）。
	PackagesScopeMachine PackagesScope = 2
)

// 要求の選択。
type PackagesOptions uint32

const (
	// 導入：起動の入口を開始メニューに置く。
	PackagesOptionsMenu PackagesOptions = 1 << 0
	// 導入：起動の入口をデスクトップに置く。
	PackagesOptionsDesktop PackagesOptions = 1 << 1
	// 削除：アプリのデータのフォルダーを残す。
	PackagesOptionsKeepData PackagesOptions = 1 << 2
	// 修理：アプリのデータのフォルダーを消して初めの状態に戻す。
	PackagesOptionsResetData PackagesOptions = 1 << 3
)

// 記録の旗（package、installed、generation、file の記録）。entry の記録の flags は起動の入口の旗で、別の意味。
type PackageMarks uint32

const (
	// 呼ぶ側の利用者の範囲（入っている範囲、入れられる範囲、入れられない範囲）。
	PackageMarksUser PackageMarks = 1 << 0
	// マシンの範囲。
	PackageMarksMachine PackageMarks = 1 << 1
	// OS の印を持つ。
	PackageMarksOs PackageMarks = 1 << 4
	// 発行者を確かめられない。
	PackageMarksUnverified PackageMarks = 1 << 5
	// generation：その範囲の今の世代。
	PackageMarksCurrent PackageMarks = 1 << 6
	// generation：次の起動を待つ世代。
	PackageMarksPending PackageMarks = 1 << 7
	// file：添えたパッケージのファイルから中身を入れ替えた。
	PackageMarksRepaired PackageMarks = 1 << 8
)

// 答えの種類。
type PackagesReplyKind uint32

const (
	// 要求の答え。result が結果。
	PackagesReplyKindDone PackagesReplyKind = 1
	// 導入の途中：done と total が書いた byte と書く全部。
	PackagesReplyKindProgress PackagesReplyKind = 2
	// 見張り：世代が変わった。記録は無い。
	PackagesReplyKindChanged PackagesReplyKind = 3
)

// 記録の種類と、文字の欄（first〜fourth）と数の欄の意味。
type PackageRecordKind uint32

const (
	// パッケージ。文字はアプリの身元、表示名、表示する版、フォルダーの名前。number は増えるだけの版の番号、size は
	// ファイルの大きさの合計、hash は宣言の SHA-256。
	PackageRecordKindPackage PackageRecordKind = 1
	// 調べたパッケージと同じアプリの身元ですでに入っているパッケージ。欄は package と同じ。
	PackageRecordKindInstalled PackageRecordKind = 2
	// 起動の入口。文字は表示名と、走らせるもののパッケージの中の相対のパス。
	PackageRecordKindEntry PackageRecordKind = 3
	// 求める権限。文字は名前（execute は実行できる記憶を新しく作る権利）。
	PackageRecordKindPermission PackageRecordKind = 4
	// 重なり。number は package_conflict、文字は重なった名前、相手のアプリの身元、利用者に見せる文。
	PackageRecordKindConflict PackageRecordKind = 5
	// ハッシュの合わないファイル。文字はパッケージの中の相対のパス、hash と size は宣言の値。
	PackageRecordKindFile PackageRecordKind = 6
	// 世代。number は範囲の中の世代の番号、hash は世代の文書。
	PackageRecordKindGeneration PackageRecordKind = 7
	// 古い版のファイルを使っているアプリ。number はアプリの番号、文字はファイルのパッケージのアプリの身元と表示名。
	PackageRecordKindApp PackageRecordKind = 8
	// 入れられない理由。文字は利用者に見せる文。
	PackageRecordKindProblem PackageRecordKind = 9
)

// 重なり（導入すれば断る宣言）。
type PackageConflict uint32

const (
	// nocturne. で始まるアプリの身元か、ほかの範囲に入っている同じ身元。
	PackageConflictIdentity PackageConflict = 1
	// 同じ土台のフォルダーの名前。
	PackageConflictFolder PackageConflict = 2
	// 公開するライブラリーの契約の名前と major。
	PackageConflictLibrary PackageConflict = 3
	// 呼び出し元の区画の中の実装の、拡張ポイントと鍵。
	PackageConflictImplementation PackageConflict = 4
	// サービスの名前。
	PackageConflictService PackageConflict = 5
	// 同じ範囲のコマンドの名前。
	PackageConflictCommand PackageConflict = 6
	// OS の印を求めた。
	PackageConflictOs PackageConflict = 7
	// システムのケイパビリティを求めた。
	PackageConflictCapability PackageConflict = 8
)

// 答えの頭。
type PackagesAnswerInfo struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 0 か負の結果コード。失敗の答えも理由の記録（conflict、file、problem）を持ちうる。導入の結果が restart なら、世代は
	// 入り、次の起動で効く。
	Result int64
	Kind PackagesReplyKind
	ReservedPad uint32
	Done uint64
	Total uint64
	// 記録の数。
	Count uint64
}

// PackagesAnswerInfo の最初の版の大きさ。
const PackagesAnswerInfoFirstBytes = 48

var _ = [1]struct{}{}[unsafe.Sizeof(PackagesAnswerInfo{})-48]
var _ = [1]struct{}{}[unsafe.Offsetof(PackagesAnswerInfo{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(PackagesAnswerInfo{}.Result)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(PackagesAnswerInfo{}.Kind)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(PackagesAnswerInfo{}.ReservedPad)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(PackagesAnswerInfo{}.Done)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(PackagesAnswerInfo{}.Total)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(PackagesAnswerInfo{}.Count)-40]

// 答えの一つの記録。文字は無ければ空。
type PackageRecord struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Kind PackageRecordKind
	// package_marks（entry の記録は起動の入口の旗）。
	Flags uint32
	Number uint64
	Size uint64
	// SHA-256。
	Hash [32]uint8
	First unsafe.Pointer
	FirstBytes uint64
	Second unsafe.Pointer
	SecondBytes uint64
	Third unsafe.Pointer
	ThirdBytes uint64
	Fourth unsafe.Pointer
	FourthBytes uint64
}

// SetFirst は first に v を置く。s は v より長く生きない。
func (s *PackageRecord) SetFirst(v string) {
	s.First = unsafe.Pointer(unsafe.StringData(v))
	s.FirstBytes = uint64(len(v))
}

// FirstString は first を写した文字列。
func (s *PackageRecord) FirstString() string {
	return string(unsafe.Slice((*byte)(s.First), s.FirstBytes))
}

// SetSecond は second に v を置く。s は v より長く生きない。
func (s *PackageRecord) SetSecond(v string) {
	s.Second = unsafe.Pointer(unsafe.StringData(v))
	s.SecondBytes = uint64(len(v))
}

// SecondString は second を写した文字列。
func (s *PackageRecord) SecondString() string {
	return string(unsafe.Slice((*byte)(s.Second), s.SecondBytes))
}

// SetThird は third に v を置く。s は v より長く生きない。
func (s *PackageRecord) SetThird(v string) {
	s.Third = unsafe.Pointer(unsafe.StringData(v))
	s.ThirdBytes = uint64(len(v))
}

// ThirdString は third を写した文字列。
func (s *PackageRecord) ThirdString() string {
	return string(unsafe.Slice((*byte)(s.Third), s.ThirdBytes))
}

// SetFourth は fourth に v を置く。s は v より長く生きない。
func (s *PackageRecord) SetFourth(v string) {
	s.Fourth = unsafe.Pointer(unsafe.StringData(v))
	s.FourthBytes = uint64(len(v))
}

// FourthString は fourth を写した文字列。
func (s *PackageRecord) FourthString() string {
	return string(unsafe.Slice((*byte)(s.Fourth), s.FourthBytes))
}

// PackageRecord の最初の版の大きさ。
const PackageRecordFirstBytes = 128

var _ = [1]struct{}{}[unsafe.Sizeof(PackageRecord{})-128]
var _ = [1]struct{}{}[unsafe.Offsetof(PackageRecord{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(PackageRecord{}.Kind)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(PackageRecord{}.Flags)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(PackageRecord{}.Number)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(PackageRecord{}.Size)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(PackageRecord{}.Hash)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(PackageRecord{}.First)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(PackageRecord{}.Second)-80]
var _ = [1]struct{}{}[unsafe.Offsetof(PackageRecord{}.Third)-96]
var _ = [1]struct{}{}[unsafe.Offsetof(PackageRecord{}.Fourth)-112]

// サービスの答えの一通。
//
// packages_answer_release が解放する。0 は無い。
type PackagesAnswer uintptr

// 何通も答える要求（導入と見張り）。チャネル（packages_call_channel）を receivable と closed で待ち、packages_call_take で
// 一通ずつ取るので、待つ間も窓は応答する。閉じると終わっていない導入は取り消される。
//
// packages_call_close が解放する。0 は無い。
type PackagesCall uintptr

// 計測を分ける段。work の単位は段ごとに、訪ねた（試みた）node と box、候補の画素、入力の byte で、出来上がった出力の数
// ではない。
type ParallelStage uint32

const (
	ParallelStageGeneric ParallelStage = 0
	ParallelStageStyle ParallelStage = 1
	ParallelStageIntrinsic ParallelStage = 2
	ParallelStageLayout ParallelStage = 3
	ParallelStageRaster ParallelStage = 4
	ParallelStageImageDecode ParallelStage = 5
	ParallelStageImageConvert ParallelStage = 6
	ParallelStageImageScale ParallelStage = 7
	ParallelStageCssParse ParallelStage = 8
)

// 段の計測の累積。worker の時間は含みの経過時間で、CPU の時間ではない。sampled_cpus と sampled_helper_cpus は標本で見た
// 走りの CPU の数（全体と助け手）で、移る仕事は標本に出ない CPU も使いうる。
type ParallelStats struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Batches uint64
	Items uint64
	HelperItems uint64
	Work uint64
	HelperWork uint64
	WallMs uint64
	WorkerMs uint64
	HelperMs uint64
	SampledCpus uint64
	SampledHelperCpus uint64
}

// ParallelStats の最初の版の大きさ。
const ParallelStatsFirstBytes = 88

var _ = [1]struct{}{}[unsafe.Sizeof(ParallelStats{})-88]
var _ = [1]struct{}{}[unsafe.Offsetof(ParallelStats{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(ParallelStats{}.Batches)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(ParallelStats{}.Items)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(ParallelStats{}.HelperItems)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(ParallelStats{}.Work)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(ParallelStats{}.HelperWork)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(ParallelStats{}.WallMs)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(ParallelStats{}.WorkerMs)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(ParallelStats{}.HelperMs)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(ParallelStats{}.SampledCpus)-72]
var _ = [1]struct{}{}[unsafe.Offsetof(ParallelStats{}.SampledHelperCpus)-80]

// 呼ぶ側のスレッドで、仕事の合間に呼ばれる（UI の世話）。
type ParallelServiceFunc func()

// 台帳の行の旗。
type ProgramFlags uint32

const (
	// 開始メニューに出す。
	ProgramFlagsMenu ProgramFlags = 1 << 0
	// デスクトップにアイコンを出す。
	ProgramFlagsDesktop ProgramFlags = 1 << 1
	// 入力方式のエンジン（設定の「入力方式」の一覧に出る）。
	ProgramFlagsInputMethod ProgramFlags = 1 << 2
	// OS の印のパッケージの入口：利用者は消せない。
	ProgramFlagsOs ProgramFlags = 1 << 3
	// 呼ぶ側の利用者の世代のパッケージの入口（無ければマシンの世代）。
	ProgramFlagsUser ProgramFlags = 1 << 4
)

// 台帳の一つのプログラム。
type Program struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 台帳の番号：このプロセスの間、同じアプリの身元と入口に同じ値。入口を持たない登録されたプログラム（サービスと
	// ヘルパー）は 0 で、名前はファイルの名前。
	Id uint32
	Flags ProgramFlags
	// 今の言語の表示名。
	Name unsafe.Pointer
	NameBytes uint64
	// 起動の入口の走らせるものの、ビューの中のパス。
	Path unsafe.Pointer
	PathBytes uint64
	// 起動の入口のアイコンのファイルの、ビューの中のパス。無ければ空。
	Icon unsafe.Pointer
	IconBytes uint64
	// アプリの身元。
	Identity unsafe.Pointer
	IdentityBytes uint64
	// 宣言がパスの後ろに渡す引数を、それぞれ 0 の byte で終えて並べたもの。
	Arguments unsafe.Pointer
	ArgumentsCount uint64
	ArgumentCount uint32
	ReservedTail uint32
}

// SetName は name に v を置く。s は v より長く生きない。
func (s *Program) SetName(v string) {
	s.Name = unsafe.Pointer(unsafe.StringData(v))
	s.NameBytes = uint64(len(v))
}

// NameString は name を写した文字列。
func (s *Program) NameString() string {
	return string(unsafe.Slice((*byte)(s.Name), s.NameBytes))
}

// SetPath は path に v を置く。s は v より長く生きない。
func (s *Program) SetPath(v string) {
	s.Path = unsafe.Pointer(unsafe.StringData(v))
	s.PathBytes = uint64(len(v))
}

// PathString は path を写した文字列。
func (s *Program) PathString() string {
	return string(unsafe.Slice((*byte)(s.Path), s.PathBytes))
}

// SetIcon は icon に v を置く。s は v より長く生きない。
func (s *Program) SetIcon(v string) {
	s.Icon = unsafe.Pointer(unsafe.StringData(v))
	s.IconBytes = uint64(len(v))
}

// IconString は icon を写した文字列。
func (s *Program) IconString() string {
	return string(unsafe.Slice((*byte)(s.Icon), s.IconBytes))
}

// SetIdentity は identity に v を置く。s は v より長く生きない。
func (s *Program) SetIdentity(v string) {
	s.Identity = unsafe.Pointer(unsafe.StringData(v))
	s.IdentityBytes = uint64(len(v))
}

// IdentityString は identity を写した文字列。
func (s *Program) IdentityString() string {
	return string(unsafe.Slice((*byte)(s.Identity), s.IdentityBytes))
}

// SetArguments は arguments に v を置く。s は v より長く生きない。
func (s *Program) SetArguments(v []uint8) {
	s.Arguments = unsafe.Pointer(unsafe.SliceData(v))
	s.ArgumentsCount = uint64(len(v))
}

// ArgumentsSlice は arguments の指すメモリ（写さない）。
func (s *Program) ArgumentsSlice() []uint8 {
	return unsafe.Slice((*uint8)(s.Arguments), s.ArgumentsCount)
}

// Program の最初の版の大きさ。
const ProgramFirstBytes = 104

var _ = [1]struct{}{}[unsafe.Sizeof(Program{})-104]
var _ = [1]struct{}{}[unsafe.Offsetof(Program{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(Program{}.Id)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(Program{}.Flags)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(Program{}.Name)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(Program{}.Path)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(Program{}.Icon)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(Program{}.Identity)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(Program{}.Arguments)-80]
var _ = [1]struct{}{}[unsafe.Offsetof(Program{}.ArgumentCount)-96]
var _ = [1]struct{}{}[unsafe.Offsetof(Program{}.ReservedTail)-100]

// 文書の種類の組：種類（小文字の拡張子で点なし。"*" はどの種類も）と、それを開けるプログラム。
type ProgramClaim struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Id uint32
	// その種類を呼ぶ側の利用者が今開くプログラムの番号。
	Current uint32
	Type unsafe.Pointer
	TypeBytes uint64
}

// SetType は type に v を置く。s は v より長く生きない。
func (s *ProgramClaim) SetType(v string) {
	s.Type = unsafe.Pointer(unsafe.StringData(v))
	s.TypeBytes = uint64(len(v))
}

// TypeString は type を写した文字列。
func (s *ProgramClaim) TypeString() string {
	return string(unsafe.Slice((*byte)(s.Type), s.TypeBytes))
}

// ProgramClaim の最初の版の大きさ。
const ProgramClaimFirstBytes = 32

var _ = [1]struct{}{}[unsafe.Sizeof(ProgramClaim{})-32]
var _ = [1]struct{}{}[unsafe.Offsetof(ProgramClaim{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(ProgramClaim{}.Id)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(ProgramClaim{}.Current)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(ProgramClaim{}.Type)-16]

// パッケージが宣言するコマンド。
type ProgramCommand struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Name unsafe.Pointer
	NameBytes uint64
	// 起動するビューの中の完全なパス。
	Path unsafe.Pointer
	PathBytes uint64
	// 宣言がパスの後ろに渡す引数を、それぞれ 0 の byte で終えて並べたもの。
	Arguments unsafe.Pointer
	ArgumentsCount uint64
	ArgumentCount uint32
	ReservedTail uint32
}

// SetName は name に v を置く。s は v より長く生きない。
func (s *ProgramCommand) SetName(v string) {
	s.Name = unsafe.Pointer(unsafe.StringData(v))
	s.NameBytes = uint64(len(v))
}

// NameString は name を写した文字列。
func (s *ProgramCommand) NameString() string {
	return string(unsafe.Slice((*byte)(s.Name), s.NameBytes))
}

// SetPath は path に v を置く。s は v より長く生きない。
func (s *ProgramCommand) SetPath(v string) {
	s.Path = unsafe.Pointer(unsafe.StringData(v))
	s.PathBytes = uint64(len(v))
}

// PathString は path を写した文字列。
func (s *ProgramCommand) PathString() string {
	return string(unsafe.Slice((*byte)(s.Path), s.PathBytes))
}

// SetArguments は arguments に v を置く。s は v より長く生きない。
func (s *ProgramCommand) SetArguments(v []uint8) {
	s.Arguments = unsafe.Pointer(unsafe.SliceData(v))
	s.ArgumentsCount = uint64(len(v))
}

// ArgumentsSlice は arguments の指すメモリ（写さない）。
func (s *ProgramCommand) ArgumentsSlice() []uint8 {
	return unsafe.Slice((*uint8)(s.Arguments), s.ArgumentsCount)
}

// ProgramCommand の最初の版の大きさ。
const ProgramCommandFirstBytes = 64

var _ = [1]struct{}{}[unsafe.Sizeof(ProgramCommand{})-64]
var _ = [1]struct{}{}[unsafe.Offsetof(ProgramCommand{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(ProgramCommand{}.Name)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(ProgramCommand{}.Path)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(ProgramCommand{}.Arguments)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(ProgramCommand{}.ArgumentCount)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(ProgramCommand{}.ReservedTail)-60]

// 文書を選ぶ窓の種類。
type DocumentAskKind uint32

const (
	// ある文書を一つ選ぶ。
	DocumentAskKindOpen DocumentAskKind = 1
	// ある文書か新しい名前を一つ選ぶ。上書きは窓が確かめる。
	DocumentAskKindSave DocumentAskKind = 2
	// ある文書を一つ以上選ぶ。
	DocumentAskKindOpenMany DocumentAskKind = 3
	// あるフォルダーを一つ選ぶ。
	DocumentAskKindFolder DocumentAskKind = 4
)

// プログラムの一覧のスナップショット。
//
// program_list_release が解放する。0 は無い。
type ProgramList uintptr

// 文書の種類の組のスナップショット。
//
// program_claim_list_release が解放する。0 は無い。
type ProgramClaimList uintptr

// コマンドのスナップショット。
//
// program_command_list_release が解放する。0 は無い。
type ProgramCommandList uintptr

// 文書を選ぶ窓で利用者が選んだ完全なパス。
//
// document_choice_release が解放する。0 は無い。
type DocumentChoice uintptr

// セッションの知らせの種類。
type ServiceSessionKind uint32

const (
	// セッションが始まった。
	ServiceSessionKindBegin ServiceSessionKind = 2
	// セッションが終わった。
	ServiceSessionKindEnd ServiceSessionKind = 3
)

// サービスの実例の状態。
type ServiceState uint32

const (
	// 動いていない。要求が来れば起こす。
	ServiceStateStopped ServiceState = 0
	// 依存の準備を待っている。
	ServiceStateWaiting ServiceState = 1
	// 起こした。準備の知らせを待っている。
	ServiceStateStarting ServiceState = 2
	// 準備の知らせを受けた。
	ServiceStateRunning ServiceState = 3
	// 落ちた。宣言の間隔の後に起こし直す。
	ServiceStateBackoff ServiceState = 4
	// 起こし直しを諦めた。restart の依頼を待つ。
	ServiceStateFailed ServiceState = 5
	// プログラムがこの媒体に無い（宣言で許されている）。
	ServiceStateAbsent ServiceState = 6
)

// 管理者への操作（管理者の級以上）。
type ServiceControl uint32

const (
	ServiceControlRestart ServiceControl = 3
	ServiceControlStop ServiceControl = 4
)

// サービスの実例の今。装置の実装の実例は name と program が実装のイメージの名、argument が装置の id の 16 進数。
// OS の印の無いパッケージのサービスはセッションごとの実例で、argument はセッションの番号の 10 進数。
type ServiceStatus struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Name [64]byte
	Argument [16]byte
	Program [64]byte
	// 起こす級（0 は利用者、1 は管理者、2 はシステム）。
	IdentityClass uint32
	State ServiceState
	// 今の健康な期間に起こし直した回数。
	Restarts uint32
	RestartsAllowed uint32
	// 動いているアプリの番号。無ければ 0。
	App uint64
	// 最後に起こせなかったか諦めたわけ（負の結果コード）。起こせたら 0。
	Failure int64
	// その状態に入った単調時計の ns。
	StateSince uint64
}

// ServiceStatus の最初の版の大きさ。
const ServiceStatusFirstBytes = 192

var _ = [1]struct{}{}[unsafe.Sizeof(ServiceStatus{})-192]
var _ = [1]struct{}{}[unsafe.Offsetof(ServiceStatus{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(ServiceStatus{}.Name)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(ServiceStatus{}.Argument)-72]
var _ = [1]struct{}{}[unsafe.Offsetof(ServiceStatus{}.Program)-88]
var _ = [1]struct{}{}[unsafe.Offsetof(ServiceStatus{}.IdentityClass)-152]
var _ = [1]struct{}{}[unsafe.Offsetof(ServiceStatus{}.State)-156]
var _ = [1]struct{}{}[unsafe.Offsetof(ServiceStatus{}.Restarts)-160]
var _ = [1]struct{}{}[unsafe.Offsetof(ServiceStatus{}.RestartsAllowed)-164]
var _ = [1]struct{}{}[unsafe.Offsetof(ServiceStatus{}.App)-168]
var _ = [1]struct{}{}[unsafe.Offsetof(ServiceStatus{}.Failure)-176]
var _ = [1]struct{}{}[unsafe.Offsetof(ServiceStatus{}.StateSince)-184]

// 機械の電源の変更。
type MachinePowerOp uint32

const (
	MachinePowerOpPowerOff MachinePowerOp = 1
	MachinePowerOpReboot MachinePowerOp = 2
	MachinePowerOpSleep MachinePowerOp = 4
	MachinePowerOpHibernate MachinePowerOp = 5
)

// 画面の絵の大きさ（画素）。
type ScreenSize struct {
	Width uint32
	Height uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(ScreenSize{})-8]
var _ = [1]struct{}{}[unsafe.Offsetof(ScreenSize{}.Height)-4]

// サービスの実例の一覧のスナップショット。
//
// service_list_release が解放する。0 は無い。
type ServiceList uintptr

// 画面の部分の絵（0xAARRGGBB の画素、行の間は width 画素）。
//
// screen_picture_release が解放する。0 は無い。
type ScreenPicture uintptr

// 見張りの宛先の「全部」（setting_watch の domain と key）。領域 program と同じ数なので、domain に渡すと全部の領域になる。
const SettingAny uint32 = 4294967295

// 値の byte の数の上限。
const SettingValueMax uint32 = 65536

// 鍵の名の byte の数の上限（終わりの 0 を含む）。名は ASCII の小文字、数字、'.'、'-'。
const SettingNameMax uint32 = 48

// 選べる値の一覧（choices）の長さの上限。
const SettingChoicesMax uint32 = 16

// 領域 time の鍵：利用者の時間帯の tz の名（string、利用者ごと）。空は自動（機械の地方時）。読むのは time_zone_user。
const SettingTimeZone uint32 = 0

// 領域 network の鍵：網とプログラムがこの機械を指す名前（string、RFC 1123 2.1 のホスト名のラベル）。読むのは machine_name。
const SettingMachineName uint32 = 5

// 設定の領域。program はアプリの鍵の領域で、適用の相手が無い。
type SettingDomain uint32

const (
	// 起動より前に要る値（開発用のカーネルだけが宣言する）。
	SettingDomainBoot SettingDomain = 0
	SettingDomainAudio SettingDomain = 1
	SettingDomainDisplay SettingDomain = 2
	SettingDomainWindow SettingDomain = 3
	SettingDomainInput SettingDomain = 4
	SettingDomainPower SettingDomain = 5
	SettingDomainNetwork SettingDomain = 6
	SettingDomainTime SettingDomain = 7
	SettingDomainLanguage SettingDomain = 8
	SettingDomainPackages SettingDomain = 9
	// 呼ぶ側のプログラムの鍵。
	SettingDomainProgram SettingDomain = 4294967295
)

// 値の形。
type SettingType uint32

const (
	// i32 の 0 か 1。
	SettingTypeBool SettingType = 0
	// i32。範囲は宣言の min と max。
	SettingTypeInt SettingType = 1
	// 網の相手の住所とポート（net の型と同じ並び）。
	SettingTypeEndpoint SettingType = 2
	// setting_monitor_mode。
	SettingTypeMonitorMode SettingType = 3
	// setting_monitor_place。
	SettingTypeMonitorPlace SettingType = 4
	// u64 の装置の番号（setting_device）。0 は無し。
	SettingTypeDevice SettingType = 5
	// 入力の装置ごとの記録の並び（カーネルの鍵だけ。値は自分の長さを持つ記録）。
	SettingTypeInputDevice SettingType = 6
	// i32 の選択肢の番号。
	SettingTypeEnum SettingType = 16
	// UTF-8（終わりの 0 なし）。最長の byte の数は宣言の max。
	SettingTypeString SettingType = 17
	// 網の adapter の固定の住所（住所、router、接頭辞の bit。網のサービスの鍵だけ）。
	SettingTypeNetFixed SettingType = 18
	// setting_auto_int。
	SettingTypeAutoInt SettingType = 19
)

// 値の持ち方。
type SettingScope uint32

const (
	// 機械に一つ。変えるのは管理者の級以上。
	SettingScopeMachine SettingScope = 0
	// 利用者ごと。変えるのは本人。
	SettingScopeUser SettingScope = 1
	// 装置ごと（setting_id の device）。変えるのは管理者の級以上。
	SettingScopeDevice SettingScope = 2
	// 利用者ごと、プログラムごと。読み書きするのはそのプログラムだけ。
	SettingScopeProgram SettingScope = 3
	// 利用者ごと、装置ごと。変えるのは本人。
	SettingScopeUserDevice SettingScope = 4
)

// 適用の仕方。
type SettingApply uint32

const (
	// 持ち主へ渡し、その場で効く。
	SettingApplyNow SettingApply = 0
	// 期限つきの試し（setting_try）を経て確定する。
	SettingApplyTrial SettingApply = 1
	// 持ち主へ渡し、次の起動から効く。
	SettingApplyRestart SettingApply = 2
	// 適用の相手が無い。保存と見張りだけ。
	SettingApplyNone SettingApply = 3
)

// 宣言の旗。
type SettingDeclFlags uint32

const (
	// 値を窓に出さない（鍵の文字など）。
	SettingDeclFlagsSecret SettingDeclFlags = 1 << 0
	// この機械では効かない（持ち主の申告）。窓は出さず、settings は変更を断る。
	SettingDeclFlagsUnavailable SettingDeclFlags = 1 << 2
	// setting_list の答えだけ：呼ぶ側はこの鍵を書けない（級が足りない）。
	SettingDeclFlagsReadOnly SettingDeclFlags = 1 << 3
)

// string の値の形。settings が変更の値を確かめる。
type SettingForm uint32

const (
	// 長さだけを確かめる。
	SettingFormAny SettingForm = 0
	// ホスト名のラベル（RFC 1123 2.1、RFC 1035 2.3.4）。
	SettingFormHostLabel SettingForm = 1
	// 時間帯の表にある tz の名（time_zone_find）か、空。
	SettingFormTimeZone SettingForm = 2
)

// int（と auto_int の value）の数が数えるもの。設定の窓は単位で数を書き、選ぶ部品を決める。
type SettingUnit uint32

const (
	// 段の番号：min が一番弱い段、max が一番強い段。
	SettingUnitLevel SettingUnit = 0
	SettingUnitMilliseconds SettingUnit = 1
	SettingUnitMinutes SettingUnit = 2
	SettingUnitPercent SettingUnit = 3
	// TCP と UDP のポートの番号。
	SettingUnitPort SettingUnit = 4
	// 数えるものの個数。
	SettingUnitItems SettingUnit = 5
)

// 変更が通らなかった理由。
type SettingReason uint32

const (
	SettingReasonOk SettingReason = 0
	// 宣言が無い。
	SettingReasonUnknownKey SettingReason = 1
	// 値の長さが型に合わない。
	SettingReasonWrongType SettingReason = 2
	// 範囲の外、選択肢の外、長すぎる。
	SettingReasonOutOfRange SettingReason = 3
	// 級か本人の条件を満たさない。
	SettingReasonNotAllowed SettingReason = 4
	// 持ち主が値を受け付けなかった。
	SettingReasonApplyRefused SettingReason = 5
	// 持ち主がいない、または期限までに答えない。
	SettingReasonApplyGone SettingReason = 6
	// 保存に失敗し、適用を戻した。
	SettingReasonSaveFailed SettingReason = 7
	// 試しの中でない（期限で戻った後を含む）。
	SettingReasonNoTrial SettingReason = 8
	// 試しの要る鍵に setting_set が来た。
	SettingReasonNeedsTrial SettingReason = 9
	// 同じ鍵の適用の答えを待っている。
	SettingReasonBusy SettingReason = 10
	// 宣言の型、範囲、既定、名前が正しくない。
	SettingReasonBadDeclaration SettingReason = 11
	// setting_set_if の条件：今の値が読んだ値と違う。
	SettingReasonNotTheSame SettingReason = 12
	// 文字が宣言の形（setting_form）に合わない。
	SettingReasonBadForm SettingReason = 13
	// この機械では効かない鍵。
	SettingReasonUnsupported SettingReason = 14
)

// 見張りに届いた変化。
type SettingChange uint32

const (
	// 新しい値が効いた（保存済み）。
	SettingChangeChanged SettingChange = 0
	// 試しか引く途中の値が効いた（未保存）。
	SettingChangeOnTrial SettingChange = 1
	// 試しが終わり前の値へ戻った。
	SettingChangeReverted SettingChange = 2
	// 宣言（範囲、選べる値、この機械で効くか）が変わった。id の device、program、user は 0。
	SettingChangeRedeclared SettingChange = 3
)

// カーネルの鍵の宣言の旗（setting_describe）。
type SettingDescFlags uint32

const (
	// setting_effective は一つの値の大きさの倍数の一覧を返す。
	SettingDescFlagsList SettingDescFlags = 1 << 0
	// 適用は次の起動から効く。
	SettingDescFlagsAtStart SettingDescFlags = 1 << 1
	// 一つの値の大きさが無い：値は自分の長さを持つ記録。
	SettingDescFlagsRecords SettingDescFlags = 1 << 2
	// この機械では効かない。
	SettingDescFlagsUnavailable SettingDescFlags = 1 << 3
)

// 値の宛先。program と user が 0 なら呼ぶ側のもの。program は呼ぶ側の身元の外を指せない。
type SettingId struct {
	Domain SettingDomain
	Key uint32
	// device と user_device の scope の装置（setting_device）。ほかは 0。
	Device uint64
	Program uint64
	User uint32
	Reserved uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(SettingId{})-32]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingId{}.Key)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingId{}.Device)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingId{}.Program)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingId{}.User)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingId{}.Reserved)-28]

// 持ち主が決めるか、選んだ数か（auto_int の値）。automatic が 1 なら持ち主が機械の事実から決め（value は 0）、0 なら value。
type SettingAutoInt struct {
	Value int32
	Automatic uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(SettingAutoInt{})-8]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingAutoInt{}.Automatic)-4]

// モニターごとの選択（monitor_mode の値。装置はモニターの番号）。全部 0 は選択なし。width 0 はモードの選択なし、bpc 0 は
// 出せる一番深いもの。transfer は伝達の関数（sRGB が SDR、PQ と HLG が HDR）。vrr_off が 1 ならモニターが VRR を言っても
// 使わない。sdr_white は HDR の時の SDR の白の cd/m² で、0 は BT.2100 の HDR Reference White。
type SettingMonitorMode struct {
	Width uint32
	Height uint32
	RefreshMhz uint32
	Bpc uint32
	Transfer uint32
	VrrOff uint32
	SdrWhite uint32
	Reserved uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(SettingMonitorMode{})-32]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingMonitorMode{}.Height)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingMonitorMode{}.RefreshMhz)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingMonitorMode{}.Bpc)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingMonitorMode{}.Transfer)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingMonitorMode{}.VrrOff)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingMonitorMode{}.SdrWhite)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingMonitorMode{}.Reserved)-28]

// モニターごとの配置（monitor_place の値）。placed 0 は自動（ほかの画面の右）。x、y はほかの画面と同じ座標で、負でもよい。
type SettingMonitorPlace struct {
	X int32
	Y int32
	Placed uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(SettingMonitorPlace{})-12]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingMonitorPlace{}.Y)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingMonitorPlace{}.Placed)-8]

// 網の adapter の固定の住所（net_fixed の値。装置は adapter の MAC の setting_device）。ip の family が any なら固定せず、
// IPv4 は DHCP、IPv6 はルーターの案内と DHCPv6 に従う。gateway の family が any なら router なし。prefix は接頭辞の bit の数。
type SettingNetFixed struct {
	Ip NetIp
	Gateway NetIp
	Prefix uint8
	Reserved [7]uint8
}

var _ = [1]struct{}{}[unsafe.Sizeof(SettingNetFixed{})-56]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingNetFixed{}.Gateway)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingNetFixed{}.Prefix)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingNetFixed{}.Reserved)-49]

// 鍵の宣言。アプリの鍵（領域 program）は人に見せる文（label、about、options）を持ち、システムの鍵は空にする（設定の窓が
// 鍵の名で文を引く）。保存された値は鍵の名で結ばれるので、版の間で番号を変えても値は残り、名を変えると前の値は届かない。
type SettingDecl struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Domain SettingDomain
	Key uint32
	Type SettingType
	Scope SettingScope
	Apply SettingApply
	Flags SettingDeclFlags
	// string の値の形。ほかの型は any。
	Form SettingForm
	// int と auto_int の値の意味。
	Unit SettingUnit
	// int・auto_int：範囲。string：max が最長の byte の数。enum：max が選択肢の数 − 1。bool：0 と 1。
	Min int64
	Max int64
	// bool・int・enum の既定。
	Fallback int64
	// 選べる値：choice_count が 0 なら min から step ごと（step の 0 は 1 と同じ）、ほかは choices の前の choice_count 個
	// （昇順、範囲の中）。enum の choices は今選べる選択肢の番号で、0 個なら全部。
	Step int32
	ChoiceCount uint32
	Choices [16]int32
	// string の既定。
	FallbackText [128]byte
	Name [48]byte
	Label [64]byte
	About [160]byte
	// enum の選択肢の名を max + 1 個、0 の byte で区切って並べる。
	Options [256]uint8
}

// SettingDecl の最初の版の大きさ。
const SettingDeclFirstBytes = 792

var _ = [1]struct{}{}[unsafe.Sizeof(SettingDecl{})-792]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDecl{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDecl{}.Domain)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDecl{}.Key)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDecl{}.Type)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDecl{}.Scope)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDecl{}.Apply)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDecl{}.Flags)-28]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDecl{}.Form)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDecl{}.Unit)-36]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDecl{}.Min)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDecl{}.Max)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDecl{}.Fallback)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDecl{}.Step)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDecl{}.ChoiceCount)-68]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDecl{}.Choices)-72]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDecl{}.FallbackText)-136]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDecl{}.Name)-264]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDecl{}.Label)-312]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDecl{}.About)-376]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDecl{}.Options)-536]

// カーネルに持ち主のある鍵の宣言（setting_describe）。人に見せる文はカーネルに無く、設定の窓が name で引く。
type SettingDesc struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Domain SettingDomain
	Key uint32
	Type SettingType
	// 一つの値の byte の数。records は 0。
	Size uint32
	// 今の事実。
	Flags SettingDescFlags
	Scope SettingScope
	// bool、int、enum の範囲。enum は 0 から選択肢の数 − 1。
	Low int64
	High int64
	// bool、int、enum の既定：持ち主が最初の適用の前に従っていた値。at_start の鍵では今回の起動が読んだ値。
	Fallback int64
	// サービス settings の宣言の名（setting_decl の name）。
	Name [48]byte
	Unit SettingUnit
	Step int32
	ChoiceCount uint32
	Choices [16]int32
	ReservedTail uint32
}

// SettingDesc の最初の版の大きさ。
const SettingDescFirstBytes = 184

var _ = [1]struct{}{}[unsafe.Sizeof(SettingDesc{})-184]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDesc{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDesc{}.Domain)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDesc{}.Key)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDesc{}.Type)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDesc{}.Size)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDesc{}.Flags)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDesc{}.Scope)-28]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDesc{}.Low)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDesc{}.High)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDesc{}.Fallback)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDesc{}.Name)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDesc{}.Unit)-104]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDesc{}.Step)-108]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDesc{}.ChoiceCount)-112]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDesc{}.Choices)-116]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingDesc{}.ReservedTail)-180]

// 見張りに届いた一通。
type SettingChanged struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Id SettingId
	What SettingChange
	// on_trial：試しの期限までのミリ秒（引く途中は 0）。
	RemainingMs uint32
}

// SettingChanged の最初の版の大きさ。
const SettingChangedFirstBytes = 48

var _ = [1]struct{}{}[unsafe.Sizeof(SettingChanged{})-48]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingChanged{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingChanged{}.Id)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingChanged{}.What)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingChanged{}.RemainingMs)-44]

// 持ち主への適用の依頼（setting_owner_take）。答えは serial で setting_owner_answer へ。
type SettingOwnerRequest struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Id SettingId
	Serial uint32
	ReservedTail uint32
}

// SettingOwnerRequest の最初の版の大きさ。
const SettingOwnerRequestFirstBytes = 48

var _ = [1]struct{}{}[unsafe.Sizeof(SettingOwnerRequest{})-48]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingOwnerRequest{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingOwnerRequest{}.Id)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingOwnerRequest{}.Serial)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(SettingOwnerRequest{}.ReservedTail)-44]

// 設定の見張り：見張る値が変わるたびに、チャネル（setting_watch_channel）に setting_changed が一通ずつ届く。
//
// setting_watch_close が解放する。0 は無い。
type SettingWatch uintptr

// 効果音と WAV の読み手の率（Hz）。
const SoundRate uint32 = 48000

// 流れが混ぜる前に持てる frame の数（sound_rate で約 170 ms）。
const SoundQueue uint32 = 8192

// 左右一組の標本（audio_sample の s16 の 2 channel の frame）。
type SoundFrame struct {
	Left int16
	Right int16
}

var _ = [1]struct{}{}[unsafe.Sizeof(SoundFrame{})-4]
var _ = [1]struct{}{}[unsafe.Offsetof(SoundFrame{}.Right)-2]

// 効果音の波の形。
type SoundWave uint32

const (
	SoundWaveSine SoundWave = 0
	SoundWaveSquare SoundWave = 1
	SoundWaveTriangle SoundWave = 2
	SoundWaveSaw SoundWave = 3
	// 周期ごとに新しい高さを取る雑音。音の高さが雑音の色になる。
	SoundWaveNoise SoundWave = 4
)

// WAV の文書の読み手。整数の PCM（8、16、24、32 bit）と 32 bit の浮動小数点の、どの channel の数（1 なら左右に同じ音、
// 3 以上なら初めの二つ）とどの率（sound_rate へ変える）も読む。
//
// wav_close が解放する。0 は無い。
type Wav uintptr

// WAV の文書の形式。
type WavFormat struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 文書の率（Hz）。
	Rate uint32
	// 文書の frame の数。
	Frames uint32
	Channels uint32
	// 標本の bit の数。
	Bits uint32
}

// WavFormat の最初の版の大きさ。
const WavFormatFirstBytes = 24

var _ = [1]struct{}{}[unsafe.Sizeof(WavFormat{})-24]
var _ = [1]struct{}{}[unsafe.Offsetof(WavFormat{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(WavFormat{}.Rate)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(WavFormat{}.Frames)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(WavFormat{}.Channels)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(WavFormat{}.Bits)-20]

// コンソール（窓の管理が無い機械のキー）。メッセージはキーの押下の記録で、console_receive が字にする。
type Console int32

const (
	ConsoleReceivable uint32 = 1
	ConsoleClosed uint32 = 4
)

// 端末の升の格子。
type TerminalGrid struct {
	Columns uint32
	Rows uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(TerminalGrid{})-8]
var _ = [1]struct{}{}[unsafe.Offsetof(TerminalGrid{}.Rows)-4]

// キーの修飾（窓の事象と同じ bit）。
type KeyModifier uint32

const (
	KeyModifierShift KeyModifier = 1 << 0
	KeyModifierCtrl KeyModifier = 1 << 1
	KeyModifierAlt KeyModifier = 1 << 2
	KeyModifierSuper KeyModifier = 1 << 3
	// Caps Lock が入っている。
	KeyModifierCaps KeyModifier = 1 << 4
	KeyModifierRightAlt KeyModifier = 1 << 5
	// Num Lock が入っている。
	KeyModifierNum KeyModifier = 1 << 6
	// Scroll Lock が入っている。
	KeyModifierScroll KeyModifier = 1 << 7
)

// line_read の選び。
type LineOptions uint32

const (
	// 字ごとに '*' を見せ、行を履歴に入れない。
	LineOptionsSecret LineOptions = 1 << 0
)

// Tab の補い：line のカーソル（byte の位置）の前の語に足す文字を insert にコピーし、全部の byte の数を返す。収まらなければ
// 何も足さない。候補を自分で端末に書いてよい：line_read は後で案内と行を書き直す。
type LineCompleteFunc func(line string, cursor uint64, insert []byte) uint64

// 字に訳したキー（key_translate の答え）。
type KeyText struct {
	// 字の符号位置か、窓の事象のキーの値。
	Key uint32
	// アプリが読む修飾（shift、ctrl、alt、super）。AltGr の字を出した時は alt を落とす。
	Modifiers KeyModifier
}

var _ = [1]struct{}{}[unsafe.Sizeof(KeyText{})-8]
var _ = [1]struct{}{}[unsafe.Offsetof(KeyText{}.Modifiers)-4]

// スレッドの今。
type ThreadStatus uint32

const (
	ThreadStatusRunnable ThreadStatus = 0
	// 眠り、待ち、止める呼び出しの中。
	ThreadStatusWaiting ThreadStatus = 1
	ThreadStatusEnded ThreadStatus = 2
)

// 公平の級の重みの既定で、アプリのスレッドが持てる上限（重みは 1 から）。
const ScheduleWeightDefault uint32 = 1024

// スケジュールの級。
type Schedule uint32

const (
	// 欲しがるスレッドの間で、重みに比べた CPU の割合。
	ScheduleFair Schedule = 0
	// 周期ごとの仕事（画面のコマ、音の塊）。起きると公平の級のどれより先に走る。
	ScheduleDeadline Schedule = 1
)

// スレッドの実行の統計。
type ThreadUsage struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Schedule Schedule
	Reserved1 uint32
	// 使った CPU の時間（ns）の累積。
	CpuNs uint64
	// 締め切りの予約を使い切って公平の級へ落とされた回数の累積。
	DeadlineThrottles uint64
	// 締め切りの周期（ns）。公平の級は 0。
	DeadlinePeriodNs uint64
	// 今の締め切りの予約（ns）。公平の級は 0。
	DeadlineReserveNs uint64
}

// ThreadUsage の最初の版の大きさ。
const ThreadUsageFirstBytes = 48

var _ = [1]struct{}{}[unsafe.Sizeof(ThreadUsage{})-48]
var _ = [1]struct{}{}[unsafe.Offsetof(ThreadUsage{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(ThreadUsage{}.Schedule)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(ThreadUsage{}.Reserved1)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(ThreadUsage{}.CpuNs)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(ThreadUsage{}.DeadlineThrottles)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(ThreadUsage{}.DeadlinePeriodNs)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(ThreadUsage{}.DeadlineReserveNs)-40]

// time_zone の index のうち、表の時間帯でなく固定の差（fixed_minutes）を指す値。
const TimeZoneFixed uint32 = 4294967295

// 時間帯の名の byte の数の上限（tz の一番長い名は 32 byte）。
const TimeZoneNameMax uint32 = 39

// 時間帯の名指し。表の番号はこのプロセスの中だけの値で、保存と受け渡しは名（time_zone_name）で行う。
type TimeZone struct {
	// 表の番号（time_zone_name_at の番号のうち、別名でない前の部分と同じ）か time_zone_fixed。
	Index uint32
	// index が time_zone_fixed の時の、地方時が UTC より進んでいる分（−5999〜5999）。ほかは 0。
	FixedMinutes int32
}

var _ = [1]struct{}{}[unsafe.Sizeof(TimeZone{})-8]
var _ = [1]struct{}{}[unsafe.Offsetof(TimeZone{}.FixedMinutes)-4]

// ある時の地方時の型。
type TimeZoneType struct {
	// 地方時が UTC より進んでいる秒。
	Seconds int32
	// seconds のうち夏時間の分（秒。負もある：tz の Europe/Dublin の冬）。標準時の差は seconds − daylight_saving。
	DaylightSaving int32
	// 夏時間の間（ISO C の tm_isdst）。
	Daylight uint32
	Reserved uint32
	// tz の略称："JST"、"EDT"、"+09"。
	Abbreviation [8]byte
}

var _ = [1]struct{}{}[unsafe.Sizeof(TimeZoneType{})-24]
var _ = [1]struct{}{}[unsafe.Offsetof(TimeZoneType{}.DaylightSaving)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(TimeZoneType{}.Daylight)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(TimeZoneType{}.Reserved)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(TimeZoneType{}.Abbreviation)-16]

// 地方時の時刻になる UTC の時刻（time_zone_instants）。
type TimeZoneLocal struct {
	// 1、差が減った境の重なりなら 2、差が増えた境の隙間なら 0。
	Count uint32
	Reserved uint32
	// 早い方の UTC の秒。count が 0 の時は隙間の前の差で読んだ時刻（隙間の後の時刻）で、ECMA-262 の UTC(t) の答えは
	// いつも first。
	First int64
	// count が 2 の時の遅い方。ほかは 0。
	Second int64
}

var _ = [1]struct{}{}[unsafe.Sizeof(TimeZoneLocal{})-24]
var _ = [1]struct{}{}[unsafe.Offsetof(TimeZoneLocal{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(TimeZoneLocal{}.First)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(TimeZoneLocal{}.Second)-16]

// contractFrame は C の呼び方の関数を一つ呼ぶ枠（docs/contract.md の 7 章）。並びは runtime の入口と同じ：
// 整数とアドレスの引数は ints（rdi、rsi、rdx、rcx、r8、r9）、浮動小数点は floats（xmm0〜7 の下の 64 bit）、残りは
// stack の words 語（左の引数から、呼ぶ時のスタックの低い番地から）。結果は ret（rax）と fret（xmm0）。callback は
// during call のコールバックの振り分けで、runtime の入口 index が呼ばれると、呼んだゴルーチンのスタックで
// callback(index, contractRegs の番地) を呼ぶ。
// keep はコールバックを持つ呼び出しで C に渡した番地の先（ヒープに置いて、コールバックの間も動かさず生かす）。
type contractFrame struct {
	fn       uintptr
	ints     [6]uintptr
	floats   [8]uint64
	stack    unsafe.Pointer
	words    uintptr
	ret      uintptr
	fret     uint64
	callback func(index uintptr, regs unsafe.Pointer)
	keep     []unsafe.Pointer
}

// contractRegs はコールバックが呼ばれた時のレジスターと、スタックの引数の先頭（戻りの番地の次）。振り分けは ret と
// fret に結果を書く。
type contractRegs struct {
	ints   [6]uintptr
	floats [8]uint64
	stack  uintptr
	ret    uintptr
	fret   uint64
}

// runtime の C の呼び出しの口（docs/contract.md の 7 章）。runtime が go:linkname でこの名前に渡す。
//
//go:linkname contractCall runtime.contract_call
//go:noescape
func contractCall(frame unsafe.Pointer)

//go:linkname contractRawCall runtime.contract_rawCall
//go:noescape
func contractRawCall(frame unsafe.Pointer)

// コールバックを持つ呼び出しの口。枠はヒープにある（noescape でない）。
//
//go:linkname contractCallbackCall runtime.contract_callbackCall
func contractCallbackCall(frame unsafe.Pointer)

//go:linkname contractCallbackEntry runtime.contract_callbackEntry
func contractCallbackEntry(index int) uintptr

// Error は結果コード（正の値）。宣言に無いコードもこの値で受ける（後の版で足されうる）。
type Error uint32

const (
	// 求めたもの（項、名前、チャネル）が無い。
	ErrNotFound Error = 1
	// 名前がもう使われている。
	ErrExists Error = 2
	// 呼ぶ側に許されていない。
	ErrDenied Error = 3
	// 記憶が足りない。
	ErrNoMemory Error = 4
	// 形の規則に合わない求め（受ける側の検査が返す）。
	ErrInvalid Error = 5
	// ハンドルの種類がこの操作をしない。
	ErrWrongKind Error = 6
	// ハンドルがこのアプリで開いていない。
	ErrNoHandle Error = 7
	// 使われている。
	ErrBusy Error = 8
	// まだ取るものが無い。そのイベントを待ってから呼び直す。
	ErrNotReady Error = 9
	// 相手の端が閉じた。
	ErrClosed Error = 10
	// 締め切りに着いた。
	ErrTimeout Error = 11
	// 取り消された。
	ErrCancelled Error = 12
	// 渡した場所か範囲に収まらない。
	ErrTooLarge Error = 13
	// フォルダーが空でない。
	ErrNotEmpty Error = 14
	// 装置が失敗した。
	ErrIo Error = 15
	// 知らない値か欄（受ける側の検査が返す）、または持たない機能。
	ErrUnsupported Error = 16
	// 渡した記憶が使えない。
	ErrBadAddress Error = 17
	// 呼んだアプリが止められている。
	ErrStopped Error = 18
	// フォルダーでない。
	ErrNotFolder Error = 19
	// フォルダーである。
	ErrIsFolder Error = 20
	// 読むだけの場所。
	ErrReadOnly Error = 21
	// 媒体に空きが無い。
	ErrNoSpace Error = 22
	// 文書が Nocturne のプログラムでない。
	ErrNotProgram Error = 23
	// 名前が長すぎる。
	ErrNameTooLong Error = 24
	// そのアプリが無い（呼ぶ側の子でない）。
	ErrNoApp Error = 25
	// 引数が多すぎる。
	ErrTooManyArguments Error = 26
	// 相手が接続を切った。
	ErrConnectionReset Error = 27
	// 相手が接続を断った。
	ErrConnectionRefused Error = 28
	// 住所がもう使われている。
	ErrAddressInUse Error = 29
	// 網が使えない。
	ErrNetworkDown Error = 30
	// 接続していない。
	ErrNotConnected Error = 31
	// 相手に届かない。
	ErrUnreachable Error = 32
	// 相手が約束に合わないことを言った。
	ErrProtocol Error = 33
	// 別の版の系のために組まれている。
	ErrWrongGeneration Error = 34
	// 装置か画面が電源の休止か静止の中にある。
	ErrSuspended Error = 35
	// イメージの init が互いの終わりを待つ（読み込みの待ちの輪）。
	ErrInitCycle Error = 36
	// 中身がハッシュか形の約束と合わない。
	ErrCorrupt Error = 37
	// 次の起動で効く。
	ErrRestart Error = 38
)

func (e Error) Error() string {
	switch e {
	case 1:
		return "契約 nocturne.core の結果 not_found"
	case 2:
		return "契約 nocturne.core の結果 exists"
	case 3:
		return "契約 nocturne.core の結果 denied"
	case 4:
		return "契約 nocturne.core の結果 no_memory"
	case 5:
		return "契約 nocturne.core の結果 invalid"
	case 6:
		return "契約 nocturne.core の結果 wrong_kind"
	case 7:
		return "契約 nocturne.core の結果 no_handle"
	case 8:
		return "契約 nocturne.core の結果 busy"
	case 9:
		return "契約 nocturne.core の結果 not_ready"
	case 10:
		return "契約 nocturne.core の結果 closed"
	case 11:
		return "契約 nocturne.core の結果 timeout"
	case 12:
		return "契約 nocturne.core の結果 cancelled"
	case 13:
		return "契約 nocturne.core の結果 too_large"
	case 14:
		return "契約 nocturne.core の結果 not_empty"
	case 15:
		return "契約 nocturne.core の結果 io"
	case 16:
		return "契約 nocturne.core の結果 unsupported"
	case 17:
		return "契約 nocturne.core の結果 bad_address"
	case 18:
		return "契約 nocturne.core の結果 stopped"
	case 19:
		return "契約 nocturne.core の結果 not_folder"
	case 20:
		return "契約 nocturne.core の結果 is_folder"
	case 21:
		return "契約 nocturne.core の結果 read_only"
	case 22:
		return "契約 nocturne.core の結果 no_space"
	case 23:
		return "契約 nocturne.core の結果 not_program"
	case 24:
		return "契約 nocturne.core の結果 name_too_long"
	case 25:
		return "契約 nocturne.core の結果 no_app"
	case 26:
		return "契約 nocturne.core の結果 too_many_arguments"
	case 27:
		return "契約 nocturne.core の結果 connection_reset"
	case 28:
		return "契約 nocturne.core の結果 connection_refused"
	case 29:
		return "契約 nocturne.core の結果 address_in_use"
	case 30:
		return "契約 nocturne.core の結果 network_down"
	case 31:
		return "契約 nocturne.core の結果 not_connected"
	case 32:
		return "契約 nocturne.core の結果 unreachable"
	case 33:
		return "契約 nocturne.core の結果 protocol"
	case 34:
		return "契約 nocturne.core の結果 wrong_generation"
	case 35:
		return "契約 nocturne.core の結果 suspended"
	case 36:
		return "契約 nocturne.core の結果 init_cycle"
	case 37:
		return "契約 nocturne.core の結果 corrupt"
	case 38:
		return "契約 nocturne.core の結果 restart"
	}
	return "契約 nocturne.core の結果 " + contractDecimal(uint32(e))
}

func contractDecimal(v uint32) string {
	var b [10]byte
	i := len(b)
	for {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
		if v == 0 {
			break
		}
	}
	return string(b[i:])
}

// プロバイダーと版。
const (
	Provider = "nocturne.core"
	ContractMajor uint32 = 1
	ContractMinor uint32 = 0
)

// Waiter はハンドルにイベントが来るまで呼んだゴルーチンを止める（イベントキューへのつなぎは呼ぶ側のランタイム）。
type Waiter interface {
	Wait(handle int32, event uint32) error
}

// 結果コードの文（言語の設定によらない）を text に写し、全部の byte の数を返す。code は負でも正でもよい。
func n_result_text(code int64, text unsafe.Pointer, text_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_result_text
	_f.ints[0] = uintptr(int64(code))
	_f.ints[1] = uintptr(text)
	_f.ints[2] = uintptr(text_capacity)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(text)
	return int64(_f.ret)
}

// 結果コードの文（言語の設定によらない）を text に写し、全部の byte の数を返す。code は負でも正でもよい。
func ResultText(code int64, text []byte) (_v0 uint64, _err error) {
	_r := n_result_text(code, unsafe.Pointer(unsafe.SliceData(text)), uint64(len(text)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// ハンドルを閉じる。置き換えの形で開いた文書は、閉じると保存する。
func n_handle_close(handle Handle) int64 {
	var _f contractFrame
	_f.fn = _n_handle_close
	_f.ints[0] = uintptr(int64(handle))
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// ハンドルを閉じる。置き換えの形で開いた文書は、閉じると保存する。
func HandleClose(handle Handle) (_err error) {
	_r := n_handle_close(handle)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// ハンドルの種類。
func n_handle_kind(handle Handle) int64 {
	var _f contractFrame
	_f.fn = _n_handle_kind
	_f.ints[0] = uintptr(int64(handle))
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// ハンドルの種類。
func HandleKind(handle Handle) (_v0 Kind, _err error) {
	_r := n_handle_kind(handle)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = Kind(_r)
	return
}

// 同じハンドルの二つ目の番号。錠、見張りの数、文書の版などハンドルの状態は共有し、最後の番号が閉じるまで生きる。
func n_handle_duplicate(handle Handle, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_handle_duplicate
	_f.ints[0] = uintptr(int64(handle))
	_f.ints[1] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 同じハンドルの二つ目の番号。錠、見張りの数、文書の版などハンドルの状態は共有し、最後の番号が閉じるまで生きる。
func HandleDuplicate(handle Handle) (_v0 Handle, _err error) {
	var _result Handle
	_r := n_handle_duplicate(handle, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 一つの要求と一つの応答。全部の利用者は accounts_list で読む。
func n_accounts_call(request unsafe.Pointer, reply unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_accounts_call
	_f.ints[0] = uintptr(request)
	_f.ints[1] = uintptr(reply)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(request)
	runtime.KeepAlive(reply)
	return int64(_f.ret)
}

// 一つの要求と一つの応答。全部の利用者は accounts_list で読む。
func AccountsCall(request *AccountsRequest, reply *AccountsReply) (_err error) {
	if request != nil {
		request.Bytes = uint32(unsafe.Sizeof(*request))
	}
	if reply != nil {
		reply.Bytes = uint32(unsafe.Sizeof(*reply))
	}
	_r := n_accounts_call(unsafe.Pointer(request), unsafe.Pointer(reply))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 全部の利用者を accounts に容量まで書き、全部の数を返す。
func n_accounts_list(accounts unsafe.Pointer, accounts_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_accounts_list
	_f.ints[0] = uintptr(accounts)
	_f.ints[1] = uintptr(accounts_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(accounts)
	return int64(_f.ret)
}

// 全部の利用者を accounts に容量まで書き、全部の数を返す。
func AccountsList(accounts []Account) (_v0 uint64, _err error) {
	_r := n_accounts_list(unsafe.Pointer(unsafe.SliceData(accounts)), uint64(len(accounts)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// path のプログラムを起動し、アプリのハンドル（終わると ended）を返す。終わった記録を刈り取る仕事は無い。launch が無ければ
// 引数も流れも渡さない。プログラムのイメージでないテキストの文書は、最初の行の "#!" が名指すプログラム（無ければ sh）が
// 走らせる。結び付けで起動できなければ、理由を image_failure で読む。
func n_app_launch(path unsafe.Pointer, path_bytes uint64, launch unsafe.Pointer, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_app_launch
	_f.ints[0] = uintptr(path)
	_f.ints[1] = uintptr(path_bytes)
	_f.ints[2] = uintptr(launch)
	_f.ints[3] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(path)
	runtime.KeepAlive(launch)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// path のプログラムを起動し、アプリのハンドル（終わると ended）を返す。終わった記録を刈り取る仕事は無い。launch が無ければ
// 引数も流れも渡さない。プログラムのイメージでないテキストの文書は、最初の行の "#!" が名指すプログラム（無ければ sh）が
// 走らせる。結び付けで起動できなければ、理由を image_failure で読む。
func AppLaunch(path string, launch *Launch) (_v0 App, _err error) {
	if launch != nil {
		launch.Bytes = uint32(unsafe.Sizeof(*launch))
	}
	var _result App
	_r := n_app_launch(unsafe.Pointer(unsafe.StringData(path)), uint64(len(path)), unsafe.Pointer(launch), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 三つの流れのうち、このアプリの端末へつながる流れ（terminal）の組。子を自分の端末につなげる起動元が launch の terminal
// に入れる。
func n_launch_terminal(input Handle, output Handle, log Handle) Stream {
	var _f contractFrame
	_f.fn = _n_launch_terminal
	_f.ints[0] = uintptr(int64(input))
	_f.ints[1] = uintptr(int64(output))
	_f.ints[2] = uintptr(int64(log))
	contractRawCall(unsafe.Pointer(&_f))
	return Stream(uint32(_f.ret))
}

// 三つの流れのうち、このアプリの端末へつながる流れ（terminal）の組。子を自分の端末につなげる起動元が launch の terminal
// に入れる。
func LaunchTerminal(input Handle, output Handle, log Handle) (_v0 Stream) {
	_r := n_launch_terminal(input, output, log)
	_v0 = _r
	return
}

// アプリが終わっていれば、その終わり方を end に書く。until まで待ち、過ぎれば timeout。呼んだ時に過ぎた until は待たずに
// 見る：まだなら not_ready。
func n_app_result(app App, until uint64, end unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_app_result
	_f.ints[0] = uintptr(int64(app))
	_f.ints[1] = uintptr(until)
	_f.ints[2] = uintptr(end)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(end)
	return int64(_f.ret)
}

// アプリが終わっていれば、その終わり方を end に書く。until まで待ち、過ぎれば timeout。呼んだ時に過ぎた until は待たずに
// 見る：まだなら not_ready。
func AppResult(app App, until uint64, end *AppEnd) (_err error) {
	if end != nil {
		end.Bytes = uint32(unsafe.Sizeof(*end))
	}
	_r := n_app_result(app, until, unsafe.Pointer(end))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 終わり方の行の文（result_text と同じく言語の設定によらない）を text にコピーし、全部の byte の数を返す。
func n_app_end_text(end unsafe.Pointer, text unsafe.Pointer, text_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_app_end_text
	_f.ints[0] = uintptr(end)
	_f.ints[1] = uintptr(text)
	_f.ints[2] = uintptr(text_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(end)
	runtime.KeepAlive(text)
	return int64(_f.ret)
}

// 終わり方の行の文（result_text と同じく言語の設定によらない）を text にコピーし、全部の byte の数を返す。
func AppEndText(end *AppEnd, text []byte) (_v0 uint64, _err error) {
	if end != nil {
		end.Bytes = uint32(unsafe.Sizeof(*end))
	}
	_r := n_app_end_text(unsafe.Pointer(end), unsafe.Pointer(unsafe.SliceData(text)), uint64(len(text)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 終わり方がプログラムの成功か：exited で code 0。
func n_app_end_success(end unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_app_end_success
	_f.ints[0] = uintptr(end)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(end)
	return int64(_f.ret)
}

// 終わり方がプログラムの成功か：exited で code 0。
func AppEndSuccess(end *AppEnd) (_v0 bool, _err error) {
	if end != nil {
		end.Bytes = uint32(unsafe.Sizeof(*end))
	}
	_r := n_app_end_success(unsafe.Pointer(end))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _r != 0
	return
}

// このアプリを失敗として打ち切る（aborted）。from は打ち切りを呼んだ番地で、待つ者に見せる。戻らない。
func n_app_abort(from uint64) {
	var _f contractFrame
	_f.fn = _n_app_abort
	_f.ints[0] = uintptr(from)
	contractCall(unsafe.Pointer(&_f))
}

// このアプリを失敗として打ち切る（aborted）。from は打ち切りを呼んだ番地で、待つ者に見せる。戻らない。
func AppAbort(from uint64) {
	n_app_abort(from)
}

// アプリを止める。
func n_app_stop(app App, options AppStopOptions) int64 {
	var _f contractFrame
	_f.fn = _n_app_stop
	_f.ints[0] = uintptr(int64(app))
	_f.ints[1] = uintptr(options)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// アプリを止める。
func AppStop(app App, options AppStopOptions) (_err error) {
	_r := n_app_stop(app, options)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// このアプリの識別子。
func n_app_self() uint64 {
	var _f contractFrame
	_f.fn = _n_app_self
	contractRawCall(unsafe.Pointer(&_f))
	return uint64(_f.ret)
}

// このアプリの識別子。
func AppSelf() (_v0 uint64) {
	_r := n_app_self()
	_v0 = _r
	return
}

// このアプリを起動したアプリの識別子。無いか終わったなら not_found。
func n_app_parent(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_app_parent
	_f.ints[0] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// このアプリを起動したアプリの識別子。無いか終わったなら not_found。
func AppParent() (_v0 uint64, _err error) {
	var _result uint64
	_r := n_app_parent(unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 走っているアプリを、アプリの一覧が見せる識別子で開く。
func n_app_open(id uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_app_open
	_f.ints[0] = uintptr(id)
	_f.ints[1] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 走っているアプリを、アプリの一覧が見せる識別子で開く。
func AppOpen(id uint64) (_v0 App, _err error) {
	var _result App
	_r := n_app_open(id, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// ハンドルのアプリの識別子（終わった後も。識別子は使い回さない）。
func n_app_id(app App, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_app_id
	_f.ints[0] = uintptr(int64(app))
	_f.ints[1] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// ハンドルのアプリの識別子（終わった後も。識別子は使い回さない）。
func AppId(app App) (_v0 uint64, _err error) {
	var _result uint64
	_r := n_app_id(app, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 識別子 id のアプリが終わったと分かっているか：app_open が no_app を言う。届かない（denied）アプリと、見るのに失敗した
// 時は偽。
func n_app_has_ended(id uint64) uint8 {
	var _f contractFrame
	_f.fn = _n_app_has_ended
	_f.ints[0] = uintptr(id)
	contractCall(unsafe.Pointer(&_f))
	return uint8(_f.ret)
}

// 識別子 id のアプリが終わったと分かっているか：app_open が no_app を言う。届かない（denied）アプリと、見るのに失敗した
// 時は偽。
func AppHasEnded(id uint64) (_v0 bool) {
	_r := n_app_has_ended(id)
	_v0 = _r != 0
	return
}

// ハンドルのアプリの今。終わりが始まった後は no_app。
func n_app_info(app App, status unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_app_info
	_f.ints[0] = uintptr(int64(app))
	_f.ints[1] = uintptr(status)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(status)
	return int64(_f.ret)
}

// ハンドルのアプリの今。終わりが始まった後は no_app。
func AppInfo(app App, status *AppStatus) (_err error) {
	if status != nil {
		status.Bytes = uint32(unsafe.Sizeof(*status))
	}
	_r := n_app_info(app, unsafe.Pointer(status))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// ハンドルのアプリの起動の段の時刻、ページフォールト、頁の数。終わったアプリも読め、今の頁は 0。
func n_app_stats(app App, usage unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_app_stats
	_f.ints[0] = uintptr(int64(app))
	_f.ints[1] = uintptr(usage)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(usage)
	return int64(_f.ret)
}

// ハンドルのアプリの起動の段の時刻、ページフォールト、頁の数。終わったアプリも読め、今の頁は 0。
func AppStats(app App, usage *AppUsage) (_err error) {
	if usage != nil {
		usage.Bytes = uint32(unsafe.Sizeof(*usage))
	}
	_r := n_app_stats(app, unsafe.Pointer(usage))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// このアプリが起動した走っているアプリの識別子を ids の容量まで書き、全部の数を返す（ハンドルは app_open で）。
func n_app_children(ids unsafe.Pointer, ids_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_app_children
	_f.ints[0] = uintptr(ids)
	_f.ints[1] = uintptr(ids_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(ids)
	return int64(_f.ret)
}

// このアプリが起動した走っているアプリの識別子を ids の容量まで書き、全部の数を返す（ハンドルは app_open で）。
func AppChildren(ids []uint64) (_v0 uint64, _err error) {
	_r := n_app_children(unsafe.Pointer(unsafe.SliceData(ids)), uint64(len(ids)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// このアプリのスレッド（thread_create の番号）の今。ほかは not_found。
func n_thread_state(thread uint32) int64 {
	var _f contractFrame
	_f.fn = _n_thread_state
	_f.ints[0] = uintptr(thread)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// このアプリのスレッド（thread_create の番号）の今。ほかは not_found。
func ThreadState(thread uint32) (_v0 ThreadStatus, _err error) {
	_r := n_thread_state(thread)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = ThreadStatus(_r)
	return
}

// このアプリのスレッドが使った CPU の時間（ns。終わったスレッドも）。
func n_app_cpu_ns() uint64 {
	var _f contractFrame
	_f.fn = _n_app_cpu_ns
	contractCall(unsafe.Pointer(&_f))
	return uint64(_f.ret)
}

// このアプリのスレッドが使った CPU の時間（ns。終わったスレッドも）。
func AppCpuNs() (_v0 uint64) {
	_r := n_app_cpu_ns()
	_v0 = _r
	return
}

// このアプリの私的なページの今の byte。
func n_app_memory() uint64 {
	var _f contractFrame
	_f.fn = _n_app_memory
	contractCall(unsafe.Pointer(&_f))
	return uint64(_f.ret)
}

// このアプリの私的なページの今の byte。
func AppMemory() (_v0 uint64) {
	_r := n_app_memory()
	_v0 = _r
	return
}

// メッセージが系の記録に足されるチャネル。開いた者が admin 以上なら、channel_receive で記録の本文も受ける（最初の受け
// 取りの時にカーネルが持つ一番古い記録から）。
func n_system_log_open(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_system_log_open
	_f.ints[0] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// メッセージが系の記録に足されるチャネル。開いた者が admin 以上なら、channel_receive で記録の本文も受ける（最初の受け
// 取りの時にカーネルが持つ一番古い記録から）。
func SystemLogOpen() (_v0 Channel, _err error) {
	var _result Channel
	_r := n_system_log_open(unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 起動の引数の数。
func n_argument_count() uint64 {
	var _f contractFrame
	_f.fn = _n_argument_count
	contractRawCall(unsafe.Pointer(&_f))
	return uint64(_f.ret)
}

// 起動の引数の数。
func ArgumentCount() (_v0 uint64) {
	_r := n_argument_count()
	_v0 = _r
	return
}

// index 番目の引数を text にコピーし、全部の byte の数を返す。
func n_argument(index uint64, text unsafe.Pointer, text_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_argument
	_f.ints[0] = uintptr(index)
	_f.ints[1] = uintptr(text)
	_f.ints[2] = uintptr(text_capacity)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(text)
	return int64(_f.ret)
}

// index 番目の引数を text にコピーし、全部の byte の数を返す。
func Argument(index uint64, text []byte) (_v0 uint64, _err error) {
	_r := n_argument(index, unsafe.Pointer(unsafe.SliceData(text)), uint64(len(text)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 起動の環境の項（"NAME=value"）の数。
func n_environment_count() uint64 {
	var _f contractFrame
	_f.fn = _n_environment_count
	contractRawCall(unsafe.Pointer(&_f))
	return uint64(_f.ret)
}

// 起動の環境の項（"NAME=value"）の数。
func EnvironmentCount() (_v0 uint64) {
	_r := n_environment_count()
	_v0 = _r
	return
}

// index 番目の環境の項を text にコピーし、全部の byte の数を返す。
func n_environment(index uint64, text unsafe.Pointer, text_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_environment
	_f.ints[0] = uintptr(index)
	_f.ints[1] = uintptr(text)
	_f.ints[2] = uintptr(text_capacity)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(text)
	return int64(_f.ret)
}

// index 番目の環境の項を text にコピーし、全部の byte の数を返す。
func Environment(index uint64, text []byte) (_v0 uint64, _err error) {
	_r := n_environment(index, unsafe.Pointer(unsafe.SliceData(text)), uint64(len(text)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// このアプリの入力の流れ。無ければ not_found。
func n_input(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_input
	_f.ints[0] = uintptr(result)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// このアプリの入力の流れ。無ければ not_found。
func Input() (_v0 Handle, _err error) {
	var _result Handle
	_r := n_input(unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// このアプリの出力の流れ。
func n_output(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_output
	_f.ints[0] = uintptr(result)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// このアプリの出力の流れ。
func Output() (_v0 Handle, _err error) {
	var _result Handle
	_r := n_output(unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// このアプリの記録の流れ。
func n_log(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_log
	_f.ints[0] = uintptr(result)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// このアプリの記録の流れ。
func Log() (_v0 Handle, _err error) {
	var _result Handle
	_r := n_log(unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// プログラム（find_program）をこのアプリの入力、出力、記録、フォルダー、端末で起動し、終わり方を end に書く。arguments は
// launch の arguments と同じ形。until を過ぎれば timeout で、アプリは走り続ける。呼ぶ側が実行できる記憶を新しく作る権利を
// 持てば、それも渡す。
func n_run_wait(path unsafe.Pointer, path_bytes uint64, arguments unsafe.Pointer, arguments_bytes uint64, until uint64, end unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_run_wait
	_f.ints[0] = uintptr(path)
	_f.ints[1] = uintptr(path_bytes)
	_f.ints[2] = uintptr(arguments)
	_f.ints[3] = uintptr(arguments_bytes)
	_f.ints[4] = uintptr(until)
	_f.ints[5] = uintptr(end)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(path)
	runtime.KeepAlive(arguments)
	runtime.KeepAlive(end)
	return int64(_f.ret)
}

// プログラム（find_program）をこのアプリの入力、出力、記録、フォルダー、端末で起動し、終わり方を end に書く。arguments は
// launch の arguments と同じ形。until を過ぎれば timeout で、アプリは走り続ける。呼ぶ側が実行できる記憶を新しく作る権利を
// 持てば、それも渡す。
func RunWait(path string, arguments string, until uint64, end *AppEnd) (_err error) {
	if end != nil {
		end.Bytes = uint32(unsafe.Sizeof(*end))
	}
	_r := n_run_wait(unsafe.Pointer(unsafe.StringData(path)), uint64(len(path)), unsafe.Pointer(unsafe.StringData(arguments)), uint64(len(arguments)), until, unsafe.Pointer(end))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// プログラムの文書の完全なパスを path にコピーする。フォルダーを持たない名前（"clang"）は、マシンの世代と自分の利用者の世代の
// パッケージが宣言するコマンドの名前で、プログラムの台帳が答えるパス。ほかの名前は完全なパスにして、その文書か、無く
// 名前が .NOS で終わらなければ .NOS を足した文書。無ければ not_found。
func n_find_program(name unsafe.Pointer, name_bytes uint64, path unsafe.Pointer, path_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_find_program
	_f.ints[0] = uintptr(name)
	_f.ints[1] = uintptr(name_bytes)
	_f.ints[2] = uintptr(path)
	_f.ints[3] = uintptr(path_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(name)
	runtime.KeepAlive(path)
	return int64(_f.ret)
}

// プログラムの文書の完全なパスを path にコピーする。フォルダーを持たない名前（"clang"）は、マシンの世代と自分の利用者の世代の
// パッケージが宣言するコマンドの名前で、プログラムの台帳が答えるパス。ほかの名前は完全なパスにして、その文書か、無く
// 名前が .NOS で終わらなければ .NOS を足した文書。無ければ not_found。
func FindProgram(name string, path []byte) (_v0 uint64, _err error) {
	_r := n_find_program(unsafe.Pointer(unsafe.StringData(name)), uint64(len(name)), unsafe.Pointer(unsafe.SliceData(path)), uint64(len(path)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 範囲 user（0 はマシン、ほかは利用者の番号）の今の世代の文書（part 0）か、その世代の文書のパッケージの並びの i 番目の
// 宣言の文書（part i + 1）を読むために開く。マシンは誰でも、利用者の範囲はその利用者と admin 以上が開ける。
func n_generation_open(user uint32, part uint32, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_generation_open
	_f.ints[0] = uintptr(user)
	_f.ints[1] = uintptr(part)
	_f.ints[2] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 範囲 user（0 はマシン、ほかは利用者の番号）の今の世代の文書（part 0）か、その世代の文書のパッケージの並びの i 番目の
// 宣言の文書（part i + 1）を読むために開く。マシンは誰でも、利用者の範囲はその利用者と admin 以上が開ける。
func GenerationOpen(user uint32, part uint32) (_v0 Document, _err error) {
	var _result Document
	_r := n_generation_open(user, part, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 世代が切り替わると受け取れる見張り。
func n_generation_watch(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_generation_watch
	_f.ints[0] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 世代が切り替わると受け取れる見張り。
func GenerationWatch() (_v0 Watch, _err error) {
	var _result Watch
	_r := n_generation_watch(unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// format の鳴らす流れを開く。流れは format のまま受け、サービスが選んだ出口の形式へ変える。
func n_audio_open(format unsafe.Pointer, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_audio_open
	_f.ints[0] = uintptr(format)
	_f.ints[1] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(format)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// format の鳴らす流れを開く。流れは format のまま受け、サービスが選んだ出口の形式へ変える。
func AudioOpen(format *AudioFormat) (_v0 AudioStream, _err error) {
	if format != nil {
		format.Bytes = uint32(unsafe.Sizeof(*format))
	}
	var _result AudioStream
	_r := n_audio_open(unsafe.Pointer(format), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// frames（format の frame を並べたもの。byte の数は frame の大きさの倍数）のうち輪に収まる分を写し、写した frame の数を
// 返す。空きが無ければ until まで空きを待つ（until が過ぎていれば待たない）。サービスが起き直した時は、接続し直して数を
// 続ける。
func n_audio_submit(stream AudioStream, frames unsafe.Pointer, frames_count uint64, until uint64) int64 {
	var _f contractFrame
	_f.fn = _n_audio_submit
	_f.ints[0] = uintptr(stream)
	_f.ints[1] = uintptr(frames)
	_f.ints[2] = uintptr(frames_count)
	_f.ints[3] = uintptr(until)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(frames)
	return int64(_f.ret)
}

// frames（format の frame を並べたもの。byte の数は frame の大きさの倍数）のうち輪に収まる分を写し、写した frame の数を
// 返す。空きが無ければ until まで空きを待つ（until が過ぎていれば待たない）。サービスが起き直した時は、接続し直して数を
// 続ける。
func AudioSubmit(stream AudioStream, frames []uint8, until uint64) (_v0 uint64, _err error) {
	_r := n_audio_submit(stream, unsafe.Pointer(unsafe.SliceData(frames)), uint64(len(frames)), until)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 流れの今を state に書く。鳴っている間は呼び出しが無い。
func n_audio_stream_status(stream AudioStream, state unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_audio_stream_status
	_f.ints[0] = uintptr(stream)
	_f.ints[1] = uintptr(state)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(state)
	return int64(_f.ret)
}

// 流れの今を state に書く。鳴っている間は呼び出しが無い。
func AudioStreamStatus(stream AudioStream, state *AudioStreamState) (_err error) {
	if state != nil {
		state.Bytes = uint32(unsafe.Sizeof(*state))
	}
	_r := n_audio_stream_status(stream, unsafe.Pointer(state))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 書いた音と、出口へ渡してまだ鳴り始めていない音を捨てる。戻った時には捨ててある。
func n_audio_flush(stream AudioStream) int64 {
	var _f contractFrame
	_f.fn = _n_audio_flush
	_f.ints[0] = uintptr(stream)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 書いた音と、出口へ渡してまだ鳴り始めていない音を捨てる。戻った時には捨ててある。
func AudioFlush(stream AudioStream) (_err error) {
	_r := n_audio_flush(stream)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 流れを閉じる。書いた音が鳴り終わるまで（出口が居なくなればそこまで）待ってから戻る。
func n_audio_close(stream AudioStream) {
	var _f contractFrame
	_f.fn = _n_audio_close
	_f.ints[0] = uintptr(stream)
	contractCall(unsafe.Pointer(&_f))
}

// 流れを閉じる。書いた音が鳴り終わるまで（出口が居なくなればそこまで）待ってから戻る。
func AudioClose(stream AudioStream) {
	n_audio_close(stream)
}

// 鳴らす出口と、それぞれの今の決め（audio_port）の一覧を取る。
func n_audio_outputs(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_audio_outputs
	_f.ints[0] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 鳴らす出口と、それぞれの今の決め（audio_port）の一覧を取る。
func AudioOutputs() (_v0 AudioPortList, _err error) {
	var _result AudioPortList
	_r := n_audio_outputs(unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 録る入口の一覧を取る（playing は今の入口）。
func n_audio_inputs(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_audio_inputs
	_f.ints[0] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 録る入口の一覧を取る（playing は今の入口）。
func AudioInputs() (_v0 AudioPortList, _err error) {
	var _result AudioPortList
	_r := n_audio_inputs(unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 一覧の項の数。
func n_audio_port_list_count(list AudioPortList) uint64 {
	var _f contractFrame
	_f.fn = _n_audio_port_list_count
	_f.ints[0] = uintptr(list)
	contractRawCall(unsafe.Pointer(&_f))
	return uint64(_f.ret)
}

// 一覧の項の数。
func AudioPortListCount(list AudioPortList) (_v0 uint64) {
	_r := n_audio_port_list_count(list)
	_v0 = _r
	return
}

// 一覧の index の項を port に書く。index が数を超えれば not_found。
func n_audio_port_list_item(list AudioPortList, index uint64, port unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_audio_port_list_item
	_f.ints[0] = uintptr(list)
	_f.ints[1] = uintptr(index)
	_f.ints[2] = uintptr(port)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(port)
	return int64(_f.ret)
}

// 一覧の index の項を port に書く。index が数を超えれば not_found。
func AudioPortListItem(list AudioPortList, index uint64, port *AudioPort) (_err error) {
	if port != nil {
		port.Bytes = uint32(unsafe.Sizeof(*port))
	}
	_r := n_audio_port_list_item(list, index, unsafe.Pointer(port))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 一覧を放す。
func n_audio_port_list_release(list AudioPortList) {
	var _f contractFrame
	_f.fn = _n_audio_port_list_release
	_f.ints[0] = uintptr(list)
	contractCall(unsafe.Pointer(&_f))
}

// 一覧を放す。
func AudioPortListRelease(list AudioPortList) {
	n_audio_port_list_release(list)
}

// 鳴らしている出口の名前（audio_port の label）を name に写し、全部の byte の数を返す。鳴らしている出口が無ければ
// not_found。
func n_audio_output_name(name unsafe.Pointer, name_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_audio_output_name
	_f.ints[0] = uintptr(name)
	_f.ints[1] = uintptr(name_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(name)
	return int64(_f.ret)
}

// 鳴らしている出口の名前（audio_port の label）を name に写し、全部の byte の数を返す。鳴らしている出口が無ければ
// not_found。
func AudioOutputName(name []byte) (_v0 uint64, _err error) {
	_r := n_audio_output_name(unsafe.Pointer(unsafe.SliceData(name)), uint64(len(name)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 録る入口の名前（audio_output_name と同じ形）。
func n_audio_input_name(name unsafe.Pointer, name_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_audio_input_name
	_f.ints[0] = uintptr(name)
	_f.ints[1] = uintptr(name_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(name)
	return int64(_f.ret)
}

// 録る入口の名前（audio_output_name と同じ形）。
func AudioInputName(name []byte) (_v0 uint64, _err error) {
	_r := n_audio_input_name(unsafe.Pointer(unsafe.SliceData(name)), uint64(len(name)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 出口と入口の一覧（audio_outputs と audio_inputs が返すもの）の見張りを開く。変わるたびに見張りが受け取れる。音量と
// 消音の変化は設定の見張りで知る。
func n_audio_watch(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_audio_watch
	_f.ints[0] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 出口と入口の一覧（audio_outputs と audio_inputs が返すもの）の見張りを開く。変わるたびに見張りが受け取れる。音量と
// 消音の変化は設定の見張りで知る。
func AudioWatch() (_v0 Channel, _err error) {
	var _result Channel
	_r := n_audio_watch(unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 見張りに溜まった知らせを全部取り、その数を返す。知らせが無ければ not_ready。
func n_audio_watch_take(watch Channel) int64 {
	var _f contractFrame
	_f.fn = _n_audio_watch_take
	_f.ints[0] = uintptr(int64(watch))
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 見張りに溜まった知らせを全部取り、その数を返す。知らせが無ければ not_ready。
func AudioWatchTake(watch Channel) (_v0 uint64, _err error) {
	_r := n_audio_watch_take(watch)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// AudioWatchTakeWait は AudioWatchTake を呼び、進めない間はイベントを w で待って呼び直す。
func AudioWatchTakeWait(w Waiter, watch Channel) (uint64, error) {
	for {
		_v0, _err := AudioWatchTake(watch)
		if _err != Error(9) {
			return _v0, _err
		}
		if _err := w.Wait(int32(watch), ChannelReceivable); _err != nil {
			return _v0, _err
		}
	}
}

// format の録る流れを開く。止まった流れで始まり、audio_capture_start で録り始める。録るには許しが要る：許しが無ければ
// denied で、初めて開こうとしたプログラムは許しを問う一覧に載る（audio_permits）。
func n_audio_capture_open(format unsafe.Pointer, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_audio_capture_open
	_f.ints[0] = uintptr(format)
	_f.ints[1] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(format)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// format の録る流れを開く。止まった流れで始まり、audio_capture_start で録り始める。録るには許しが要る：許しが無ければ
// denied で、初めて開こうとしたプログラムは許しを問う一覧に載る（audio_permits）。
func AudioCaptureOpen(format *AudioFormat) (_v0 AudioCapture, _err error) {
	if format != nil {
		format.Bytes = uint32(unsafe.Sizeof(*format))
	}
	var _result AudioCapture
	_r := n_audio_capture_open(unsafe.Pointer(format), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 録り始める。入口が一つも無ければ not_found。
func n_audio_capture_start(capture AudioCapture) int64 {
	var _f contractFrame
	_f.fn = _n_audio_capture_start
	_f.ints[0] = uintptr(capture)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 録り始める。入口が一つも無ければ not_found。
func AudioCaptureStart(capture AudioCapture) (_err error) {
	_r := n_audio_capture_start(capture)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 録るのを止める。輪に残った分は読める。
func n_audio_capture_stop(capture AudioCapture) int64 {
	var _f contractFrame
	_f.fn = _n_audio_capture_stop
	_f.ints[0] = uintptr(capture)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 録るのを止める。輪に残った分は読める。
func AudioCaptureStop(capture AudioCapture) (_err error) {
	_r := n_audio_capture_stop(capture)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 録った音を frames（format の frame を並べる場所。byte の数は frame の大きさの倍数）に写し、写した frame の数を返す。
// 読める音が無ければ until まで待つ（until が過ぎていれば待たない）。録り始めていなければ not_ready、許しが取り消されて
// いれば denied。サービスが起き直した時は、輪に残った音を読み終えてから接続し直し、録った frame の数を続ける。
func n_audio_capture_read(capture AudioCapture, frames unsafe.Pointer, frames_capacity uint64, until uint64) int64 {
	var _f contractFrame
	_f.fn = _n_audio_capture_read
	_f.ints[0] = uintptr(capture)
	_f.ints[1] = uintptr(frames)
	_f.ints[2] = uintptr(frames_capacity)
	_f.ints[3] = uintptr(until)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(frames)
	return int64(_f.ret)
}

// 録った音を frames（format の frame を並べる場所。byte の数は frame の大きさの倍数）に写し、写した frame の数を返す。
// 読める音が無ければ until まで待つ（until が過ぎていれば待たない）。録り始めていなければ not_ready、許しが取り消されて
// いれば denied。サービスが起き直した時は、輪に残った音を読み終えてから接続し直し、録った frame の数を続ける。
func AudioCaptureRead(capture AudioCapture, frames []uint8, until uint64) (_v0 uint64, _err error) {
	_r := n_audio_capture_read(capture, unsafe.Pointer(unsafe.SliceData(frames)), uint64(len(frames)), until)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 録る流れの今を state に書く。
func n_audio_capture_status(capture AudioCapture, state unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_audio_capture_status
	_f.ints[0] = uintptr(capture)
	_f.ints[1] = uintptr(state)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(state)
	return int64(_f.ret)
}

// 録る流れの今を state に書く。
func AudioCaptureStatus(capture AudioCapture, state *AudioCaptureState) (_err error) {
	if state != nil {
		state.Bytes = uint32(unsafe.Sizeof(*state))
	}
	_r := n_audio_capture_status(capture, unsafe.Pointer(state))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 録る流れを閉じる。
func n_audio_capture_close(capture AudioCapture) {
	var _f contractFrame
	_f.fn = _n_audio_capture_close
	_f.ints[0] = uintptr(capture)
	contractCall(unsafe.Pointer(&_f))
}

// 録る流れを閉じる。
func AudioCaptureClose(capture AudioCapture) {
	n_audio_capture_close(capture)
}

// 録る許しの一覧を permits に書き、全部の数を返す。システムの身元の呼び手だけ（ほかは denied）。
func n_audio_permits(permits unsafe.Pointer, permits_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_audio_permits
	_f.ints[0] = uintptr(permits)
	_f.ints[1] = uintptr(permits_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(permits)
	return int64(_f.ret)
}

// 録る許しの一覧を permits に書き、全部の数を返す。システムの身元の呼び手だけ（ほかは denied）。
func AudioPermits(permits []AudioPermitEntry) (_v0 uint64, _err error) {
	_r := n_audio_permits(unsafe.Pointer(unsafe.SliceData(permits)), uint64(len(permits)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 利用者 user のプログラム program の録る許しを state にする。asked にすると許しの記録を消す。allowed でなくなった相手の
// 録る流れは止まる。システムの身元の呼び手だけ（ほかは denied）。決めた者は同じ内容を利用者の設定 audio_permits に
// audio_permits_encode の書式で書き、起動をまたいで残す。
func n_audio_permit(user uint32, program uint64, state AudioPermitState) int64 {
	var _f contractFrame
	_f.fn = _n_audio_permit
	_f.ints[0] = uintptr(user)
	_f.ints[1] = uintptr(program)
	_f.ints[2] = uintptr(state)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 利用者 user のプログラム program の録る許しを state にする。asked にすると許しの記録を消す。allowed でなくなった相手の
// 録る流れは止まる。システムの身元の呼び手だけ（ほかは denied）。決めた者は同じ内容を利用者の設定 audio_permits に
// audio_permits_encode の書式で書き、起動をまたいで残す。
func AudioPermit(user uint32, program uint64, state AudioPermitState) (_err error) {
	_r := n_audio_permit(user, program, state)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 設定 audio_permits の値の書式で、permits のうち利用者 user の allowed と refused を text に一行ずつ書き、全部の byte の数を
// 返す。行は 16 桁の小文字の 16 進数（プログラムの番号）、空白一つ、状態（A：allowed、R：refused）、改行。asked は問いの
// 途中の状態なので書かない。容量に収まる行だけを書く。
func n_audio_permits_encode(permits unsafe.Pointer, permits_count uint64, user uint32, text unsafe.Pointer, text_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_audio_permits_encode
	_f.ints[0] = uintptr(permits)
	_f.ints[1] = uintptr(permits_count)
	_f.ints[2] = uintptr(user)
	_f.ints[3] = uintptr(text)
	_f.ints[4] = uintptr(text_capacity)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(permits)
	runtime.KeepAlive(text)
	return int64(_f.ret)
}

// 設定 audio_permits の値の書式で、permits のうち利用者 user の allowed と refused を text に一行ずつ書き、全部の byte の数を
// 返す。行は 16 桁の小文字の 16 進数（プログラムの番号）、空白一つ、状態（A：allowed、R：refused）、改行。asked は問いの
// 途中の状態なので書かない。容量に収まる行だけを書く。
func AudioPermitsEncode(permits []AudioPermitEntry, user uint32, text []byte) (_v0 uint64, _err error) {
	_r := n_audio_permits_encode(unsafe.Pointer(unsafe.SliceData(permits)), uint64(len(permits)), user, unsafe.Pointer(unsafe.SliceData(text)), uint64(len(text)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 設定 audio_permits の値 text を読み、利用者 user の許しとして permits に書き、全部の数を返す。壊れた行は読み飛ばす。
func n_audio_permits_decode(text unsafe.Pointer, text_bytes uint64, user uint32, permits unsafe.Pointer, permits_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_audio_permits_decode
	_f.ints[0] = uintptr(text)
	_f.ints[1] = uintptr(text_bytes)
	_f.ints[2] = uintptr(user)
	_f.ints[3] = uintptr(permits)
	_f.ints[4] = uintptr(permits_capacity)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(text)
	runtime.KeepAlive(permits)
	return int64(_f.ret)
}

// 設定 audio_permits の値 text を読み、利用者 user の許しとして permits に書き、全部の数を返す。壊れた行は読み飛ばす。
func AudioPermitsDecode(text string, user uint32, permits []AudioPermitEntry) (_v0 uint64, _err error) {
	_r := n_audio_permits_decode(unsafe.Pointer(unsafe.StringData(text)), uint64(len(text)), user, unsafe.Pointer(unsafe.SliceData(permits)), uint64(len(permits)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// チャネルの組を作り、片方を返して、もう片方を other に書く。
func n_channel_pair(other unsafe.Pointer, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_channel_pair
	_f.ints[0] = uintptr(other)
	_f.ints[1] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(other)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// チャネルの組を作り、片方を返して、もう片方を other に書く。
func ChannelPair() (_v0 Channel, _v1 Channel, _err error) {
	var _o0 Channel
	var _result Channel
	_r := n_channel_pair(unsafe.Pointer(&_o0), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	_v1 = _o0
	return
}

// data を一つのメッセージとして送る。attach（負は無し）は文書、共有のページ、能力、GPU の fence と buffer、チャネルの端の
// どれかのハンドルで、メッセージと一緒に渡り、相手に新しいハンドルとして着く。
func n_channel_send(channel Channel, data unsafe.Pointer, data_count uint64, attach Handle) int64 {
	var _f contractFrame
	_f.fn = _n_channel_send
	_f.ints[0] = uintptr(int64(channel))
	_f.ints[1] = uintptr(data)
	_f.ints[2] = uintptr(data_count)
	_f.ints[3] = uintptr(int64(attach))
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(data)
	return int64(_f.ret)
}

// data を一つのメッセージとして送る。attach（負は無し）は文書、共有のページ、能力、GPU の fence と buffer、チャネルの端の
// どれかのハンドルで、メッセージと一緒に渡り、相手に新しいハンドルとして着く。
func ChannelSend(channel Channel, data []uint8, attach Handle) (_err error) {
	_r := n_channel_send(channel, unsafe.Pointer(unsafe.SliceData(data)), uint64(len(data)), attach)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// メッセージを一つ受けて data にコピーし、その byte の数を返す。メッセージが data より大きければ、受けずに大きさだけを返す
// （discard を除く）。添え物は attached に着き、無ければ -1。メッセージが無ければ not_ready。
func n_channel_receive(channel Channel, data unsafe.Pointer, data_capacity uint64, attached unsafe.Pointer, options ChannelReceiveOptions) int64 {
	var _f contractFrame
	_f.fn = _n_channel_receive
	_f.ints[0] = uintptr(int64(channel))
	_f.ints[1] = uintptr(data)
	_f.ints[2] = uintptr(data_capacity)
	_f.ints[3] = uintptr(attached)
	_f.ints[4] = uintptr(options)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(data)
	runtime.KeepAlive(attached)
	return int64(_f.ret)
}

// メッセージを一つ受けて data にコピーし、その byte の数を返す。メッセージが data より大きければ、受けずに大きさだけを返す
// （discard を除く）。添え物は attached に着き、無ければ -1。メッセージが無ければ not_ready。
func ChannelReceive(channel Channel, data []uint8, options ChannelReceiveOptions) (_v0 uint64, _v1 Handle, _err error) {
	var _o3 Handle
	_r := n_channel_receive(channel, unsafe.Pointer(unsafe.SliceData(data)), uint64(len(data)), unsafe.Pointer(&_o3), options)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	_v1 = _o3
	return
}

// ChannelReceiveWait は ChannelReceive を呼び、進めない間はイベントを w で待って呼び直す。
func ChannelReceiveWait(w Waiter, channel Channel, data []uint8, options ChannelReceiveOptions) (uint64, Handle, error) {
	for {
		_v0, _v1, _err := ChannelReceive(channel, data, options)
		if _err != Error(9) {
			return _v0, _v1, _err
		}
		if _err := w.Wait(int32(channel), ChannelReceivable); _err != nil {
			return _v0, _v1, _err
		}
	}
}

// channel_receive と同じだが、添え物と送り手を message に書く。peek は添え物を受けずに送り手を見せる。
func n_channel_receive_from(channel Channel, data unsafe.Pointer, data_capacity uint64, message unsafe.Pointer, options ChannelReceiveOptions) int64 {
	var _f contractFrame
	_f.fn = _n_channel_receive_from
	_f.ints[0] = uintptr(int64(channel))
	_f.ints[1] = uintptr(data)
	_f.ints[2] = uintptr(data_capacity)
	_f.ints[3] = uintptr(message)
	_f.ints[4] = uintptr(options)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(data)
	runtime.KeepAlive(message)
	return int64(_f.ret)
}

// channel_receive と同じだが、添え物と送り手を message に書く。peek は添え物を受けずに送り手を見せる。
func ChannelReceiveFrom(channel Channel, data []uint8, message *ChannelMessage, options ChannelReceiveOptions) (_v0 uint64, _err error) {
	if message != nil {
		message.Bytes = uint32(unsafe.Sizeof(*message))
	}
	_r := n_channel_receive_from(channel, unsafe.Pointer(unsafe.SliceData(data)), uint64(len(data)), unsafe.Pointer(message), options)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// ChannelReceiveFromWait は ChannelReceiveFrom を呼び、進めない間はイベントを w で待って呼び直す。
func ChannelReceiveFromWait(w Waiter, channel Channel, data []uint8, message *ChannelMessage, options ChannelReceiveOptions) (uint64, error) {
	for {
		_v0, _err := ChannelReceiveFrom(channel, data, message, options)
		if _err != Error(9) {
			return _v0, _err
		}
		if _err := w.Wait(int32(channel), ChannelReceivable); _err != nil {
			return _v0, _err
		}
	}
}

// メッセージが来るか、相手が全部閉じるか、until まで待つ。
func n_channel_wait(channel Channel, until uint64) int64 {
	var _f contractFrame
	_f.fn = _n_channel_wait
	_f.ints[0] = uintptr(int64(channel))
	_f.ints[1] = uintptr(until)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// メッセージが来るか、相手が全部閉じるか、until まで待つ。
func ChannelWait(channel Channel, until uint64) (_err error) {
	_r := n_channel_wait(channel, until)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// channel のもう一端の、カーネルが証明した身元。
func n_channel_peer(channel Channel, identity unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_channel_peer
	_f.ints[0] = uintptr(int64(channel))
	_f.ints[1] = uintptr(identity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(identity)
	return int64(_f.ret)
}

// channel のもう一端の、カーネルが証明した身元。
func ChannelPeer(channel Channel, identity *Identity) (_err error) {
	_r := n_channel_peer(channel, unsafe.Pointer(identity))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// このプロセスの身元。
func n_identity_self(identity unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_identity_self
	_f.ints[0] = uintptr(identity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(identity)
	return int64(_f.ret)
}

// このプロセスの身元。
func IdentitySelf(identity *Identity) (_err error) {
	_r := n_identity_self(unsafe.Pointer(identity))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// このプロセスのアプリの身元の文字列（"<発行者>.<アプリ>"）を name にコピーし、全部の byte の数を返す。身元はプロセスの
// 身元のプログラムの番号で登録簿から引く。登録されていないプログラムには無く not_found。
func n_program_identity(name unsafe.Pointer, name_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_program_identity
	_f.ints[0] = uintptr(name)
	_f.ints[1] = uintptr(name_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(name)
	return int64(_f.ret)
}

// このプロセスのアプリの身元の文字列（"<発行者>.<アプリ>"）を name にコピーし、全部の byte の数を返す。身元はプロセスの
// 身元のプログラムの番号で登録簿から引く。登録されていないプログラムには無く not_found。
func ProgramIdentity(name []byte) (_v0 uint64, _err error) {
	_r := n_program_identity(unsafe.Pointer(unsafe.SliceData(name)), uint64(len(name)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 名前のサービスへのチャネルを返す。名前はサービスの管理者が決める（カーネルは覚えない）。管理者が断れば closed。
func n_service_connect(name unsafe.Pointer, name_bytes uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_service_connect
	_f.ints[0] = uintptr(name)
	_f.ints[1] = uintptr(name_bytes)
	_f.ints[2] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(name)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 名前のサービスへのチャネルを返す。名前はサービスの管理者が決める（カーネルは覚えない）。管理者が断れば closed。
func ServiceConnect(name string) (_v0 Channel, _err error) {
	var _result Channel
	_r := n_service_connect(unsafe.Pointer(unsafe.StringData(name)), uint64(len(name)), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 名前をサービスの管理者に申し込み、受け口を返す。受け口を全部閉じると名前は消える。
func n_service_listen(name unsafe.Pointer, name_bytes uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_service_listen
	_f.ints[0] = uintptr(name)
	_f.ints[1] = uintptr(name_bytes)
	_f.ints[2] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(name)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 名前をサービスの管理者に申し込み、受け口を返す。受け口を全部閉じると名前は消える。
func ServiceListen(name string) (_v0 Channel, _err error) {
	var _result Channel
	_r := n_service_listen(unsafe.Pointer(unsafe.StringData(name)), uint64(len(name)), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 受け口へ新しいチャネルの組の片方を送り、もう片方を返す。
func n_inlet_connect(inlet Channel, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_inlet_connect
	_f.ints[0] = uintptr(int64(inlet))
	_f.ints[1] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 受け口へ新しいチャネルの組の片方を送り、もう片方を返す。
func InletConnect(inlet Channel) (_v0 Channel, _err error) {
	var _result Channel
	_r := n_inlet_connect(inlet, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 受け口から次の端を受ける。無ければ not_ready、送る側が全部閉じれば closed。受け口を受ける側が閉じると、待つ端も閉じる。
func n_inlet_accept(inlet Channel, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_inlet_accept
	_f.ints[0] = uintptr(int64(inlet))
	_f.ints[1] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 受け口から次の端を受ける。無ければ not_ready、送る側が全部閉じれば closed。受け口を受ける側が閉じると、待つ端も閉じる。
func InletAccept(inlet Channel) (_v0 Channel, _err error) {
	var _result Channel
	_r := n_inlet_accept(inlet, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// InletAcceptWait は InletAccept を呼び、進めない間はイベントを w で待って呼び直す。
func InletAcceptWait(w Waiter, inlet Channel) (Channel, error) {
	for {
		_v0, _err := InletAccept(inlet)
		if _err != Error(9) {
			return _v0, _err
		}
		if _err := w.Wait(int32(inlet), ChannelReceivable); _err != nil {
			return _v0, _err
		}
	}
}

// 空の写しを作る（世代 0）。device_ledger_update で読む。
func n_device_ledger_create(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_device_ledger_create
	_f.ints[0] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 空の写しを作る（世代 0）。device_ledger_update で読む。
func DeviceLedgerCreate() (_v0 DeviceLedger, _err error) {
	var _result DeviceLedger
	_r := n_device_ledger_create(unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 写しより新しい台帳の差分を取り込み、受けた記録の数を返す。途中で失敗すれば写しを空にし、次は全部を読み直す。
func n_device_ledger_update(ledger DeviceLedger) int64 {
	var _f contractFrame
	_f.fn = _n_device_ledger_update
	_f.ints[0] = uintptr(ledger)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 写しより新しい台帳の差分を取り込み、受けた記録の数を返す。途中で失敗すれば写しを空にし、次は全部を読み直す。
func DeviceLedgerUpdate(ledger DeviceLedger) (_v0 uint32, _err error) {
	_r := n_device_ledger_update(ledger)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint32(_r)
	return
}

// 写しの台帳の世代。
func n_device_ledger_generation(ledger DeviceLedger) uint64 {
	var _f contractFrame
	_f.fn = _n_device_ledger_generation
	_f.ints[0] = uintptr(ledger)
	contractRawCall(unsafe.Pointer(&_f))
	return uint64(_f.ret)
}

// 写しの台帳の世代。
func DeviceLedgerGeneration(ledger DeviceLedger) (_v0 uint64) {
	_r := n_device_ledger_generation(ledger)
	_v0 = _r
	return
}

// 写しの装置の数。
func n_device_ledger_count(ledger DeviceLedger) uint32 {
	var _f contractFrame
	_f.fn = _n_device_ledger_count
	_f.ints[0] = uintptr(ledger)
	contractRawCall(unsafe.Pointer(&_f))
	return uint32(_f.ret)
}

// 写しの装置の数。
func DeviceLedgerCount(ledger DeviceLedger) (_v0 uint32) {
	_r := n_device_ledger_count(ledger)
	_v0 = _r
	return
}

// index 番目（id の順）の装置を record に書く。index が数を越えれば not_found。
func n_device_ledger_item(ledger DeviceLedger, index uint32, record unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_device_ledger_item
	_f.ints[0] = uintptr(ledger)
	_f.ints[1] = uintptr(index)
	_f.ints[2] = uintptr(record)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(record)
	return int64(_f.ret)
}

// index 番目（id の順）の装置を record に書く。index が数を越えれば not_found。
func DeviceLedgerItem(ledger DeviceLedger, index uint32, record *DeviceRecord) (_err error) {
	if record != nil {
		record.Bytes = uint32(unsafe.Sizeof(*record))
	}
	_r := n_device_ledger_item(ledger, index, unsafe.Pointer(record))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// id の装置の index。写しに無ければ not_found。
func n_device_ledger_find(ledger DeviceLedger, id uint32) int64 {
	var _f contractFrame
	_f.fn = _n_device_ledger_find
	_f.ints[0] = uintptr(ledger)
	_f.ints[1] = uintptr(id)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// id の装置の index。写しに無ければ not_found。
func DeviceLedgerFind(ledger DeviceLedger, id uint32) (_v0 uint32, _err error) {
	_r := n_device_ledger_find(ledger, id)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint32(_r)
	return
}

// index 番目の装置の、鍵 key の最初の数の性質の値。無ければ not_found。
func n_device_ledger_number(ledger DeviceLedger, index uint32, key uint32, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_device_ledger_number
	_f.ints[0] = uintptr(ledger)
	_f.ints[1] = uintptr(index)
	_f.ints[2] = uintptr(key)
	_f.ints[3] = uintptr(result)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// index 番目の装置の、鍵 key の最初の数の性質の値。無ければ not_found。
func DeviceLedgerNumber(ledger DeviceLedger, index uint32, key uint32) (_v0 uint64, _err error) {
	var _result uint64
	_r := n_device_ledger_number(ledger, index, key, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// index 番目の装置の接続を容量まで書き、全部の数を返す。
func n_device_ledger_connections(ledger DeviceLedger, index uint32, connections unsafe.Pointer, connections_capacity uint64, connections_element_bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_device_ledger_connections
	_f.ints[0] = uintptr(ledger)
	_f.ints[1] = uintptr(index)
	_f.ints[2] = uintptr(connections)
	_f.ints[3] = uintptr(connections_capacity)
	_f.ints[4] = uintptr(connections_element_bytes)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(connections)
	return int64(_f.ret)
}

// index 番目の装置の接続を容量まで書き、全部の数を返す。
func DeviceLedgerConnections(ledger DeviceLedger, index uint32, connections []DeviceConnection) (_v0 uint64, _err error) {
	for _i := range connections {
		connections[_i].Bytes = uint32(unsafe.Sizeof(connections[_i]))
	}
	_r := n_device_ledger_connections(ledger, index, unsafe.Pointer(unsafe.SliceData(connections)), uint64(len(connections)), uint64(unsafe.Sizeof(DeviceConnection{})))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 写しを放す。
func n_device_ledger_free(ledger DeviceLedger) {
	var _f contractFrame
	_f.fn = _n_device_ledger_free
	_f.ints[0] = uintptr(ledger)
	contractCall(unsafe.Pointer(&_f))
}

// 写しを放す。
func DeviceLedgerFree(ledger DeviceLedger) {
	n_device_ledger_free(ledger)
}

// 台帳の装置 device（id）の口 name を開く。口が能力を求めるなら capability にその能力の handle を一つ渡し、求めないなら
// 空にする。装置か口が無ければ not_found、能力が違えば denied。
func n_device_open(device uint32, name unsafe.Pointer, name_bytes uint64, capability unsafe.Pointer, capability_count uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_device_open
	_f.ints[0] = uintptr(device)
	_f.ints[1] = uintptr(name)
	_f.ints[2] = uintptr(name_bytes)
	_f.ints[3] = uintptr(capability)
	_f.ints[4] = uintptr(capability_count)
	_f.ints[5] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(name)
	runtime.KeepAlive(capability)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 台帳の装置 device（id）の口 name を開く。口が能力を求めるなら capability にその能力の handle を一つ渡し、求めないなら
// 空にする。装置か口が無ければ not_found、能力が違えば denied。
func DeviceOpen(device uint32, name string, capability []Capability) (_v0 Device, _err error) {
	var _result Device
	_r := n_device_open(device, unsafe.Pointer(unsafe.StringData(name)), uint64(len(name)), unsafe.Pointer(unsafe.SliceData(capability)), uint64(len(capability)), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 口の op に input を渡し、output に容量まで受けて、書いた byte の数を返す。口の答え（0 以上）を answer に書く。失敗は
// 口が返す結果コードか、input と output の上限を越えた too_large、口が外された closed。
func n_device_request(device Device, op uint32, input unsafe.Pointer, input_count uint64, output unsafe.Pointer, output_capacity uint64, answer unsafe.Pointer) int64 {
	var _f contractFrame
	var _stack [1]uintptr
	_f.fn = _n_device_request
	_f.ints[0] = uintptr(int64(device))
	_f.ints[1] = uintptr(op)
	_f.ints[2] = uintptr(input)
	_f.ints[3] = uintptr(input_count)
	_f.ints[4] = uintptr(output)
	_f.ints[5] = uintptr(output_capacity)
	_stack[0] = uintptr(answer)
	_f.stack = unsafe.Pointer(&_stack[0])
	_f.words = 1
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(input)
	runtime.KeepAlive(output)
	runtime.KeepAlive(answer)
	return int64(_f.ret)
}

// 口の op に input を渡し、output に容量まで受けて、書いた byte の数を返す。口の答え（0 以上）を answer に書く。失敗は
// 口が返す結果コードか、input と output の上限を越えた too_large、口が外された closed。
func DeviceRequest(device Device, op uint32, input []uint8, output []uint8) (_v0 uint64, _v1 uint64, _err error) {
	var _o6 uint64
	_r := n_device_request(device, op, unsafe.Pointer(unsafe.SliceData(input)), uint64(len(input)), unsafe.Pointer(unsafe.SliceData(output)), uint64(len(output)), unsafe.Pointer(&_o6))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	_v1 = _o6
	return
}

// 口が見せる記憶の区画 region を共有のページにして返す。口が見せなければ unsupported。
func n_device_map(device Device, region uint32, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_device_map
	_f.ints[0] = uintptr(int64(device))
	_f.ints[1] = uintptr(region)
	_f.ints[2] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 口が見せる記憶の区画 region を共有のページにして返す。口が見せなければ unsupported。
func DeviceMap(device Device, region uint32) (_v0 Shared, _err error) {
	var _result Shared
	_r := n_device_map(device, region, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 名前 name の住所を問い、A と AAAA の両方の答えを待って、net_sort_destinations の順で addresses に容量まで書き、全部の数を
// 返す。families が空なら両方、resolver が無ければ機械の resolver に聞く。result に答えの状態を書く。名前が無ければ
// not_found。
func n_net_resolve(name unsafe.Pointer, name_bytes uint64, families DnsFamily, resolver unsafe.Pointer, until uint64, cancel unsafe.Pointer, cancel_count uint64, addresses unsafe.Pointer, addresses_capacity uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	var _stack [4]uintptr
	_f.fn = _n_net_resolve
	_f.ints[0] = uintptr(name)
	_f.ints[1] = uintptr(name_bytes)
	_f.ints[2] = uintptr(families)
	_f.ints[3] = uintptr(resolver)
	_f.ints[4] = uintptr(until)
	_f.ints[5] = uintptr(cancel)
	_stack[0] = uintptr(cancel_count)
	_stack[1] = uintptr(addresses)
	_stack[2] = uintptr(addresses_capacity)
	_stack[3] = uintptr(result)
	_f.stack = unsafe.Pointer(&_stack[0])
	_f.words = 4
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(name)
	runtime.KeepAlive(resolver)
	runtime.KeepAlive(cancel)
	runtime.KeepAlive(addresses)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 名前 name の住所を問い、A と AAAA の両方の答えを待って、net_sort_destinations の順で addresses に容量まで書き、全部の数を
// 返す。families が空なら両方、resolver が無ければ機械の resolver に聞く。result に答えの状態を書く。名前が無ければ
// not_found。
func NetResolve(name string, families DnsFamily, resolver *NetEndpoint, until uint64, cancel []Handle, addresses []NetIp, result *DnsResult) (_v0 uint64, _err error) {
	if result != nil {
		result.Bytes = uint32(unsafe.Sizeof(*result))
	}
	_r := n_net_resolve(unsafe.Pointer(unsafe.StringData(name)), uint64(len(name)), families, unsafe.Pointer(resolver), until, unsafe.Pointer(unsafe.SliceData(cancel)), uint64(len(cancel)), unsafe.Pointer(unsafe.SliceData(addresses)), uint64(len(addresses)), unsafe.Pointer(result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// name を問い始める。families と resolver は net_resolve と同じ。答えは family ごとに一通ずつ、着いた順に来る。住所の文字と
// localhost の答えも、同じ形で一通来る。
func n_dns_lookup_start(name unsafe.Pointer, name_bytes uint64, families DnsFamily, resolver unsafe.Pointer, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_dns_lookup_start
	_f.ints[0] = uintptr(name)
	_f.ints[1] = uintptr(name_bytes)
	_f.ints[2] = uintptr(families)
	_f.ints[3] = uintptr(resolver)
	_f.ints[4] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(name)
	runtime.KeepAlive(resolver)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// name を問い始める。families と resolver は net_resolve と同じ。答えは family ごとに一通ずつ、着いた順に来る。住所の文字と
// localhost の答えも、同じ形で一通来る。
func DnsLookupStart(name string, families DnsFamily, resolver *NetEndpoint) (_v0 DnsLookup, _err error) {
	var _result DnsLookup
	_r := n_dns_lookup_start(unsafe.Pointer(unsafe.StringData(name)), uint64(len(name)), families, unsafe.Pointer(resolver), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 答えを待つ channel（receivable か closed を待つ）。閉じない：lookup が持つ。
func n_dns_lookup_channel(lookup DnsLookup) Channel {
	var _f contractFrame
	_f.fn = _n_dns_lookup_channel
	_f.ints[0] = uintptr(lookup)
	contractRawCall(unsafe.Pointer(&_f))
	return Channel(int32(_f.ret))
}

// 答えを待つ channel（receivable か closed を待つ）。閉じない：lookup が持つ。
func DnsLookupChannel(lookup DnsLookup) (_v0 Channel) {
	_r := n_dns_lookup_channel(lookup)
	_v0 = _r
	return
}

// 来ている答えを一通受け、その住所を addresses に、状態を answer に書いて、住所の数を返す。数が容量より多ければ、何も
// 書かず答えを受けずに残して、その数を返す（大きな場所で呼び直す）。答えが無ければ not_ready、サービスが去れば closed。
func n_dns_lookup_take(lookup DnsLookup, addresses unsafe.Pointer, addresses_capacity uint64, answer unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_dns_lookup_take
	_f.ints[0] = uintptr(lookup)
	_f.ints[1] = uintptr(addresses)
	_f.ints[2] = uintptr(addresses_capacity)
	_f.ints[3] = uintptr(answer)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(addresses)
	runtime.KeepAlive(answer)
	return int64(_f.ret)
}

// 来ている答えを一通受け、その住所を addresses に、状態を answer に書いて、住所の数を返す。数が容量より多ければ、何も
// 書かず答えを受けずに残して、その数を返す（大きな場所で呼び直す）。答えが無ければ not_ready、サービスが去れば closed。
func DnsLookupTake(lookup DnsLookup, addresses []NetIp, answer *DnsAnswer) (_v0 uint64, _err error) {
	if answer != nil {
		answer.Bytes = uint32(unsafe.Sizeof(*answer))
	}
	_r := n_dns_lookup_take(lookup, unsafe.Pointer(unsafe.SliceData(addresses)), uint64(len(addresses)), unsafe.Pointer(answer))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 名前引きを閉じる。受けていない答えがあってもよい（サービスはそれ以上調べない）。
func n_dns_lookup_free(lookup DnsLookup) {
	var _f contractFrame
	_f.fn = _n_dns_lookup_free
	_f.ints[0] = uintptr(lookup)
	contractCall(unsafe.Pointer(&_f))
}

// 名前引きを閉じる。受けていない答えがあってもよい（サービスはそれ以上調べない）。
func DnsLookupFree(lookup DnsLookup) {
	n_dns_lookup_free(lookup)
}

// host への HTTP の接続が通る proxy（設定 network.proxy-host と network.proxy-port）。proxy の名前を proxy に容量まで書き、
// 全部の byte の数を返し、port を port に書く。proxy を通らなければ（設定が無いか、host がこの機械の中）0。
func n_net_proxy_for(host unsafe.Pointer, host_bytes uint64, proxy unsafe.Pointer, proxy_capacity uint64, port unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_net_proxy_for
	_f.ints[0] = uintptr(host)
	_f.ints[1] = uintptr(host_bytes)
	_f.ints[2] = uintptr(proxy)
	_f.ints[3] = uintptr(proxy_capacity)
	_f.ints[4] = uintptr(port)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(host)
	runtime.KeepAlive(proxy)
	runtime.KeepAlive(port)
	return int64(_f.ret)
}

// host への HTTP の接続が通る proxy（設定 network.proxy-host と network.proxy-port）。proxy の名前を proxy に容量まで書き、
// 全部の byte の数を返し、port を port に書く。proxy を通らなければ（設定が無いか、host がこの機械の中）0。
func NetProxyFor(host string, proxy []byte) (_v0 uint64, _v1 uint16, _err error) {
	var _o4 uint16
	_r := n_net_proxy_for(unsafe.Pointer(unsafe.StringData(host)), uint64(len(host)), unsafe.Pointer(unsafe.SliceData(proxy)), uint64(len(proxy)), unsafe.Pointer(&_o4))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	_v1 = _o4
	return
}

// サービス network から adapter ごとの DHCP の構成を読む。答えを until まで待つ。
func n_network_links_read(until uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_network_links_read
	_f.ints[0] = uintptr(until)
	_f.ints[1] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// サービス network から adapter ごとの DHCP の構成を読む。答えを until まで待つ。
func NetworkLinksRead(until uint64) (_v0 NetworkLinks, _err error) {
	var _result NetworkLinks
	_r := n_network_links_read(until, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 写しの adapter の数。
func n_network_links_count(links NetworkLinks) uint32 {
	var _f contractFrame
	_f.fn = _n_network_links_count
	_f.ints[0] = uintptr(links)
	contractRawCall(unsafe.Pointer(&_f))
	return uint32(_f.ret)
}

// 写しの adapter の数。
func NetworkLinksCount(links NetworkLinks) (_v0 uint32) {
	_r := n_network_links_count(links)
	_v0 = _r
	return
}

// index 番目の adapter の構成を link に書く。index が数を越えれば not_found。
func n_network_links_item(links NetworkLinks, index uint32, link unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_network_links_item
	_f.ints[0] = uintptr(links)
	_f.ints[1] = uintptr(index)
	_f.ints[2] = uintptr(link)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(link)
	return int64(_f.ret)
}

// index 番目の adapter の構成を link に書く。index が数を越えれば not_found。
func NetworkLinksItem(links NetworkLinks, index uint32, link *NetworkLink) (_err error) {
	if link != nil {
		link.Bytes = uint32(unsafe.Sizeof(*link))
	}
	_r := n_network_links_item(links, index, unsafe.Pointer(link))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 写しを放す。
func n_network_links_free(links NetworkLinks) {
	var _f contractFrame
	_f.fn = _n_network_links_free
	_f.ints[0] = uintptr(links)
	contractCall(unsafe.Pointer(&_f))
}

// 写しを放す。
func NetworkLinksFree(links NetworkLinks) {
	n_network_links_free(links)
}

// パスの文書を開く。
func n_document_open(path unsafe.Pointer, path_bytes uint64, access DocumentAccess, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_document_open
	_f.ints[0] = uintptr(path)
	_f.ints[1] = uintptr(path_bytes)
	_f.ints[2] = uintptr(access)
	_f.ints[3] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(path)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// パスの文書を開く。
func DocumentOpen(path string, access DocumentAccess) (_v0 Document, _err error) {
	var _result Document
	_r := n_document_open(unsafe.Pointer(unsafe.StringData(path)), uint64(len(path)), access, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// offset から data へ読み、読んだ byte の数を返す（終わりでは 0）。
func n_document_read_at(document Document, offset uint64, data unsafe.Pointer, data_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_document_read_at
	_f.ints[0] = uintptr(int64(document))
	_f.ints[1] = uintptr(offset)
	_f.ints[2] = uintptr(data)
	_f.ints[3] = uintptr(data_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(data)
	return int64(_f.ret)
}

// offset から data へ読み、読んだ byte の数を返す（終わりでは 0）。
func DocumentReadAt(document Document, offset uint64, data []uint8) (_v0 uint64, _err error) {
	_r := n_document_read_at(document, offset, unsafe.Pointer(unsafe.SliceData(data)), uint64(len(data)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// offset へ data を書き、書いた byte の数を返す。
func n_document_write_at(document Document, offset uint64, data unsafe.Pointer, data_count uint64) int64 {
	var _f contractFrame
	_f.fn = _n_document_write_at
	_f.ints[0] = uintptr(int64(document))
	_f.ints[1] = uintptr(offset)
	_f.ints[2] = uintptr(data)
	_f.ints[3] = uintptr(data_count)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(data)
	return int64(_f.ret)
}

// offset へ data を書き、書いた byte の数を返す。
func DocumentWriteAt(document Document, offset uint64, data []uint8) (_v0 uint64, _err error) {
	_r := n_document_write_at(document, offset, unsafe.Pointer(unsafe.SliceData(data)), uint64(len(data)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// このハンドルが読む大きさ。
func n_document_size(document Document, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_document_size
	_f.ints[0] = uintptr(int64(document))
	_f.ints[1] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// このハンドルが読む大きさ。
func DocumentSize(document Document) (_v0 uint64, _err error) {
	var _result uint64
	_r := n_document_size(document, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 開いた文書の記録（名前は空で、大きさはこのハンドルが読む大きさ）。
func n_document_info(document Document, entry unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_document_info
	_f.ints[0] = uintptr(int64(document))
	_f.ints[1] = uintptr(entry)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(entry)
	return int64(_f.ret)
}

// 開いた文書の記録（名前は空で、大きさはこのハンドルが読む大きさ）。
func DocumentInfo(document Document, entry *Entry) (_err error) {
	if entry != nil {
		entry.Bytes = uint32(unsafe.Sizeof(*entry))
	}
	_r := n_document_info(document, unsafe.Pointer(entry))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 大きさを変える。増えた byte は 0 と読む。
func n_document_set_size(document Document, size uint64) int64 {
	var _f contractFrame
	_f.fn = _n_document_set_size
	_f.ints[0] = uintptr(int64(document))
	_f.ints[1] = uintptr(size)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 大きさを変える。増えた byte は 0 と読む。
func DocumentSetSize(document Document, size uint64) (_err error) {
	_r := n_document_set_size(document, size)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// ハンドルの次の保存が自分の時刻の代わりに記録する変えた時刻（壁時計の ns。1970 より前でない）。後の書き込みか大きさの
// 変更で取り消される。読むハンドルは denied。
func n_document_set_modified(document Document, wall_ns int64) int64 {
	var _f contractFrame
	_f.fn = _n_document_set_modified
	_f.ints[0] = uintptr(int64(document))
	_f.ints[1] = uintptr(int64(wall_ns))
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// ハンドルの次の保存が自分の時刻の代わりに記録する変えた時刻（壁時計の ns。1970 より前でない）。後の書き込みか大きさの
// 変更で取り消される。読むハンドルは denied。
func DocumentSetModified(document Document, wall_ns int64) (_err error) {
	_r := n_document_set_modified(document, wall_ns)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// byte [offset, offset + length)（document_whole は終わりまで）の錠を取る。wait が偽なら待たず、取れなければ not_ready。
// wait が真なら取れるまで止まる。
func n_document_claim(document Document, offset uint64, length uint64, how DocumentClaimKind, wait uint8) int64 {
	var _f contractFrame
	_f.fn = _n_document_claim
	_f.ints[0] = uintptr(int64(document))
	_f.ints[1] = uintptr(offset)
	_f.ints[2] = uintptr(length)
	_f.ints[3] = uintptr(how)
	_f.ints[4] = uintptr(wait)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// byte [offset, offset + length)（document_whole は終わりまで）の錠を取る。wait が偽なら待たず、取れなければ not_ready。
// wait が真なら取れるまで止まる。
func DocumentClaim(document Document, offset uint64, length uint64, how DocumentClaimKind, wait bool) (_err error) {
	var _b4 uint8
	if wait {
		_b4 = 1
	}
	_r := n_document_claim(document, offset, length, how, _b4)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// その範囲そのものの錠を解く。
func n_document_release(document Document, offset uint64, length uint64) int64 {
	var _f contractFrame
	_f.fn = _n_document_release
	_f.ints[0] = uintptr(int64(document))
	_f.ints[1] = uintptr(offset)
	_f.ints[2] = uintptr(length)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// その範囲そのものの錠を解く。
func DocumentRelease(document Document, offset uint64, length uint64) (_err error) {
	_r := n_document_release(document, offset, length)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 同じ文書の edit のハンドルが、どのアプリでも共有する記憶の番号 region（bytes、初めは 0）：shared_map でマップする書ける
// 共有のページ。無ければ create が真の時に作る（偽なら not_found）。ある region と違う大きさは invalid。記憶は文書の最後の
// ハンドルが閉じるまで続く。edit でないハンドルは denied。
func n_document_memory(document Document, region uint32, bytes uint64, create uint8, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_document_memory
	_f.ints[0] = uintptr(int64(document))
	_f.ints[1] = uintptr(region)
	_f.ints[2] = uintptr(bytes)
	_f.ints[3] = uintptr(create)
	_f.ints[4] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 同じ文書の edit のハンドルが、どのアプリでも共有する記憶の番号 region（bytes、初めは 0）：shared_map でマップする書ける
// 共有のページ。無ければ create が真の時に作る（偽なら not_found）。ある region と違う大きさは invalid。記憶は文書の最後の
// ハンドルが閉じるまで続く。edit でないハンドルは denied。
func DocumentMemory(document Document, region uint32, bytes uint64, create bool) (_v0 Shared, _err error) {
	var _b3 uint8
	if create {
		_b3 = 1
	}
	var _result Shared
	_r := n_document_memory(document, region, bytes, _b3, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 読むハンドルが読むものの [offset, offset + bytes) を、shared_map で read でマップする共有のページにする：頁は初めて触れた時に
// 文書から読み、終わりの先は 0 と読む。offset は頁の倍数。変わりうるハンドルは denied。
func n_document_map(document Document, offset uint64, bytes uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_document_map
	_f.ints[0] = uintptr(int64(document))
	_f.ints[1] = uintptr(offset)
	_f.ints[2] = uintptr(bytes)
	_f.ints[3] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 読むハンドルが読むものの [offset, offset + bytes) を、shared_map で read でマップする共有のページにする：頁は初めて触れた時に
// 文書から読み、終わりの先は 0 と読む。offset は頁の倍数。変わりうるハンドルは denied。
func DocumentMap(document Document, offset uint64, bytes uint64) (_v0 Shared, _err error) {
	var _result Shared
	_r := n_document_map(document, offset, bytes, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 保存する（how のとおり）。
func n_document_commit(document Document, how DocumentCommitKind) int64 {
	var _f contractFrame
	_f.fn = _n_document_commit
	_f.ints[0] = uintptr(int64(document))
	_f.ints[1] = uintptr(how)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 保存する（how のとおり）。
func DocumentCommit(document Document, how DocumentCommitKind) (_err error) {
	_r := n_document_commit(document, how)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// パスの文書の全部を data で一度に置き換える。
func n_document_save(path unsafe.Pointer, path_bytes uint64, data unsafe.Pointer, data_count uint64) int64 {
	var _f contractFrame
	_f.fn = _n_document_save
	_f.ints[0] = uintptr(path)
	_f.ints[1] = uintptr(path_bytes)
	_f.ints[2] = uintptr(data)
	_f.ints[3] = uintptr(data_count)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(path)
	runtime.KeepAlive(data)
	return int64(_f.ret)
}

// パスの文書の全部を data で一度に置き換える。
func DocumentSave(path string, data []uint8) (_err error) {
	_r := n_document_save(unsafe.Pointer(unsafe.StringData(path)), uint64(len(path)), unsafe.Pointer(unsafe.SliceData(data)), uint64(len(data)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// パスの文書の後ろに data を足す。
func n_document_append(path unsafe.Pointer, path_bytes uint64, data unsafe.Pointer, data_count uint64) int64 {
	var _f contractFrame
	_f.fn = _n_document_append
	_f.ints[0] = uintptr(path)
	_f.ints[1] = uintptr(path_bytes)
	_f.ints[2] = uintptr(data)
	_f.ints[3] = uintptr(data_count)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(path)
	runtime.KeepAlive(data)
	return int64(_f.ret)
}

// パスの文書の後ろに data を足す。
func DocumentAppend(path string, data []uint8) (_err error) {
	_r := n_document_append(unsafe.Pointer(unsafe.StringData(path)), uint64(len(path)), unsafe.Pointer(unsafe.SliceData(data)), uint64(len(data)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// パスの文書の全部を data の容量まで読み、文書の大きさを返す。
func n_document_load(path unsafe.Pointer, path_bytes uint64, data unsafe.Pointer, data_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_document_load
	_f.ints[0] = uintptr(path)
	_f.ints[1] = uintptr(path_bytes)
	_f.ints[2] = uintptr(data)
	_f.ints[3] = uintptr(data_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(path)
	runtime.KeepAlive(data)
	return int64(_f.ret)
}

// パスの文書の全部を data の容量まで読み、文書の大きさを返す。
func DocumentLoad(path string, data []uint8) (_v0 uint64, _err error) {
	_r := n_document_load(unsafe.Pointer(unsafe.StringData(path)), uint64(len(path)), unsafe.Pointer(unsafe.SliceData(data)), uint64(len(data)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// パスの項の記録。
func n_entry_info(path unsafe.Pointer, path_bytes uint64, entry unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_entry_info
	_f.ints[0] = uintptr(path)
	_f.ints[1] = uintptr(path_bytes)
	_f.ints[2] = uintptr(entry)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(path)
	runtime.KeepAlive(entry)
	return int64(_f.ret)
}

// パスの項の記録。
func EntryInfo(path string, entry *Entry) (_err error) {
	if entry != nil {
		entry.Bytes = uint32(unsafe.Sizeof(*entry))
	}
	_r := n_entry_info(unsafe.Pointer(unsafe.StringData(path)), uint64(len(path)), unsafe.Pointer(entry))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// C: の大きさと空き。
func n_store_space(usage unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_store_space
	_f.ints[0] = uintptr(usage)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(usage)
	return int64(_f.ret)
}

// C: の大きさと空き。
func StoreSpace(usage *StoreUsage) (_err error) {
	if usage != nil {
		usage.Bytes = uint32(unsafe.Sizeof(*usage))
	}
	_r := n_store_space(unsafe.Pointer(usage))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// パスの項を消す。開いたハンドルは消した文書を読み続ける。
func n_entry_remove(path unsafe.Pointer, path_bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_entry_remove
	_f.ints[0] = uintptr(path)
	_f.ints[1] = uintptr(path_bytes)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(path)
	return int64(_f.ret)
}

// パスの項を消す。開いたハンドルは消した文書を読み続ける。
func EntryRemove(path string) (_err error) {
	_r := n_entry_remove(unsafe.Pointer(unsafe.StringData(path)), uint64(len(path)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// パスのフォルダーか文書が今から持つ変えた時刻（壁時計の ns。1970 より前でない）：フォルダーは中のものが変わるまで、
// 文書は次の保存が自分の時刻を記録するまで。呼ぶ側が消せない項は denied。
func n_entry_set_modified(path unsafe.Pointer, path_bytes uint64, wall_ns int64) int64 {
	var _f contractFrame
	_f.fn = _n_entry_set_modified
	_f.ints[0] = uintptr(path)
	_f.ints[1] = uintptr(path_bytes)
	_f.ints[2] = uintptr(int64(wall_ns))
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(path)
	return int64(_f.ret)
}

// パスのフォルダーか文書が今から持つ変えた時刻（壁時計の ns。1970 より前でない）：フォルダーは中のものが変わるまで、
// 文書は次の保存が自分の時刻を記録するまで。呼ぶ側が消せない項は denied。
func EntrySetModified(path string, wall_ns int64) (_err error) {
	_r := n_entry_set_modified(unsafe.Pointer(unsafe.StringData(path)), uint64(len(path)), wall_ns)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 項の名前を変える。to が使われていれば exists（置き換えない）。
func n_entry_move(from unsafe.Pointer, from_bytes uint64, to unsafe.Pointer, to_bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_entry_move
	_f.ints[0] = uintptr(from)
	_f.ints[1] = uintptr(from_bytes)
	_f.ints[2] = uintptr(to)
	_f.ints[3] = uintptr(to_bytes)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(from)
	runtime.KeepAlive(to)
	return int64(_f.ret)
}

// 項の名前を変える。to が使われていれば exists（置き換えない）。
func EntryMove(from string, to string) (_err error) {
	_r := n_entry_move(unsafe.Pointer(unsafe.StringData(from)), uint64(len(from)), unsafe.Pointer(unsafe.StringData(to)), uint64(len(to)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// entry_move と同じだが、文書 from が文書 to の名前を取れる。to の文書は同じ保存で消える（entry_remove と同じく、開いた
// ハンドルは持ち続ける）。ほかの項が to にあれば exists。
func n_entry_replace(from unsafe.Pointer, from_bytes uint64, to unsafe.Pointer, to_bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_entry_replace
	_f.ints[0] = uintptr(from)
	_f.ints[1] = uintptr(from_bytes)
	_f.ints[2] = uintptr(to)
	_f.ints[3] = uintptr(to_bytes)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(from)
	runtime.KeepAlive(to)
	return int64(_f.ret)
}

// entry_move と同じだが、文書 from が文書 to の名前を取れる。to の文書は同じ保存で消える（entry_remove と同じく、開いた
// ハンドルは持ち続ける）。ほかの項が to にあれば exists。
func EntryReplace(from string, to string) (_err error) {
	_r := n_entry_replace(unsafe.Pointer(unsafe.StringData(from)), uint64(len(from)), unsafe.Pointer(unsafe.StringData(to)), uint64(len(to)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// C: の見張り（watch_take）。変化は、新しく開く、entry_info、folder_list のどれかに見えた時に数える：項の作り、消し、
// 出入り、名前の変更（大文字と小文字も）、置き換え、文書の書いた中身の取り込み。見るフォルダーは中身で持つ：動いても
// 見続け、消えると見張りは closed になる。呼ぶ側に見えない項は数えない。フォルダーが無ければ not_found。
func n_entry_watch(path unsafe.Pointer, path_bytes uint64, what EntryWatchKind, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_entry_watch
	_f.ints[0] = uintptr(path)
	_f.ints[1] = uintptr(path_bytes)
	_f.ints[2] = uintptr(what)
	_f.ints[3] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(path)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// C: の見張り（watch_take）。変化は、新しく開く、entry_info、folder_list のどれかに見えた時に数える：項の作り、消し、
// 出入り、名前の変更（大文字と小文字も）、置き換え、文書の書いた中身の取り込み。見るフォルダーは中身で持つ：動いても
// 見続け、消えると見張りは closed になる。呼ぶ側に見えない項は数えない。フォルダーが無ければ not_found。
func EntryWatch(path string, what EntryWatchKind) (_v0 Watch, _err error) {
	var _result Watch
	_r := n_entry_watch(unsafe.Pointer(unsafe.StringData(path)), uint64(len(path)), what, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// パスのフォルダーを作る。
func n_folder_create(path unsafe.Pointer, path_bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_folder_create
	_f.ints[0] = uintptr(path)
	_f.ints[1] = uintptr(path_bytes)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(path)
	return int64(_f.ret)
}

// パスのフォルダーを作る。
func FolderCreate(path string) (_err error) {
	_r := n_folder_create(unsafe.Pointer(unsafe.StringData(path)), uint64(len(path)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// パスのフォルダーの、start 番目からの項を entries の容量まで書き、start から後の項の全部の数を返す。
func n_folder_list(path unsafe.Pointer, path_bytes uint64, entries unsafe.Pointer, entries_capacity uint64, entries_element_bytes uint64, start uint64) int64 {
	var _f contractFrame
	_f.fn = _n_folder_list
	_f.ints[0] = uintptr(path)
	_f.ints[1] = uintptr(path_bytes)
	_f.ints[2] = uintptr(entries)
	_f.ints[3] = uintptr(entries_capacity)
	_f.ints[4] = uintptr(entries_element_bytes)
	_f.ints[5] = uintptr(start)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(path)
	runtime.KeepAlive(entries)
	return int64(_f.ret)
}

// パスのフォルダーの、start 番目からの項を entries の容量まで書き、start から後の項の全部の数を返す。
func FolderList(path string, entries []Entry, start uint64) (_v0 uint64, _err error) {
	for _i := range entries {
		entries[_i].Bytes = uint32(unsafe.Sizeof(entries[_i]))
	}
	_r := n_folder_list(unsafe.Pointer(unsafe.StringData(path)), uint64(len(path)), unsafe.Pointer(unsafe.SliceData(entries)), uint64(len(entries)), uint64(unsafe.Sizeof(Entry{})), start)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// イベントキューを作る。
func n_events_create(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_events_create
	_f.ints[0] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// イベントキューを作る。
func EventsCreate() (_v0 Events, _err error) {
	var _result Events
	_r := n_events_create(unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// handle の interest の出来事を、token で知らせるよう見張る。同じ token の見張りは置き換わる。
func n_events_watch(events Events, handle Handle, interest Event, token uint64) int64 {
	var _f contractFrame
	_f.fn = _n_events_watch
	_f.ints[0] = uintptr(int64(events))
	_f.ints[1] = uintptr(int64(handle))
	_f.ints[2] = uintptr(interest)
	_f.ints[3] = uintptr(token)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// handle の interest の出来事を、token で知らせるよう見張る。同じ token の見張りは置き換わる。
func EventsWatch(events Events, handle Handle, interest Event, token uint64) (_err error) {
	_r := n_events_watch(events, handle, interest, token)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 番地 address の 4 byte の語が expected でなくなるか、その番地に wake_address があれば、一度だけ address を token で
// 知らせる。
func n_events_watch_address(events Events, address uint64, expected uint32, token uint64) int64 {
	var _f contractFrame
	_f.fn = _n_events_watch_address
	_f.ints[0] = uintptr(int64(events))
	_f.ints[1] = uintptr(address)
	_f.ints[2] = uintptr(expected)
	_f.ints[3] = uintptr(token)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 番地 address の 4 byte の語が expected でなくなるか、その番地に wake_address があれば、一度だけ address を token で
// 知らせる。
func EventsWatchAddress(events Events, address uint64, expected uint32, token uint64) (_err error) {
	_r := n_events_watch_address(events, address, expected, token)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 単調時計の due に、その後は period ns の格子の上で毎回（0 は一度だけ）、timer を token で知らせる。
func n_events_timer(events Events, due uint64, period uint64, token uint64) int64 {
	var _f contractFrame
	_f.fn = _n_events_timer
	_f.ints[0] = uintptr(int64(events))
	_f.ints[1] = uintptr(due)
	_f.ints[2] = uintptr(period)
	_f.ints[3] = uintptr(token)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 単調時計の due に、その後は period ns の格子の上で毎回（0 は一度だけ）、timer を token で知らせる。
func EventsTimer(events Events, due uint64, period uint64, token uint64) (_err error) {
	_r := n_events_timer(events, due, period, token)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// token の見張りを外す。
func n_events_unwatch(events Events, token uint64) int64 {
	var _f contractFrame
	_f.fn = _n_events_unwatch
	_f.ints[0] = uintptr(int64(events))
	_f.ints[1] = uintptr(token)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// token の見張りを外す。
func EventsUnwatch(events Events, token uint64) (_v0 EventsUnwatched, _err error) {
	_r := n_events_unwatch(events, token)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = EventsUnwatched(_r)
	return
}

// until まで待ち、用意のできた見張りを notifications に書き、書いた数を返す。締め切りまでに一つも無ければ timeout
// （until が過ぎていれば待たずに見る）。
func n_events_wait(events Events, notifications unsafe.Pointer, notifications_capacity uint64, until uint64) int64 {
	var _f contractFrame
	_f.fn = _n_events_wait
	_f.ints[0] = uintptr(int64(events))
	_f.ints[1] = uintptr(notifications)
	_f.ints[2] = uintptr(notifications_capacity)
	_f.ints[3] = uintptr(until)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(notifications)
	return int64(_f.ret)
}

// until まで待ち、用意のできた見張りを notifications に書き、書いた数を返す。締め切りまでに一つも無ければ timeout
// （until が過ぎていれば待たずに見る）。
func EventsWait(events Events, notifications []Notification, until uint64) (_v0 uint64, _err error) {
	_r := n_events_wait(events, unsafe.Pointer(unsafe.SliceData(notifications)), uint64(len(notifications)), until)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 見張りが前の取り出しの後に受けた変化の数を取り出す（0 は無し）。見張るものが無くなると、残りを渡した後に closed。
func n_watch_take(watch Watch) int64 {
	var _f contractFrame
	_f.fn = _n_watch_take
	_f.ints[0] = uintptr(int64(watch))
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 見張りが前の取り出しの後に受けた変化の数を取り出す（0 は無し）。見張るものが無くなると、残りを渡した後に closed。
func WatchTake(watch Watch) (_v0 uint32, _err error) {
	_r := n_watch_take(watch)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint32(_r)
	return
}

// 台帳が出す GPU のうち、Vulkan のドライバーの実装が受け持ったものを gpus に書き、全部の数を返す。実装は初めて要る時に
// 読み込み、一つの実装をプロセスに一度だけ読み込む。実装が契約を満たさないか受け持たなかった GPU は外し、二度と試さない。
// ただし実装がまだ無い時、記憶が足りない時、GPU のドライバーがまだ客を受けていない時は、次の一覧で聞き直す。呼ぶたびに
// 台帳を読み直すので、後から来た GPU は後の一覧に入る。
// ドライバーの実装の読み込み（init を走らせる）と、その関数の呼び出しを含むので、深さを決めない。
func n_gpu_list(gpus unsafe.Pointer, gpus_capacity uint64, gpus_element_bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_gpu_list
	_f.ints[0] = uintptr(gpus)
	_f.ints[1] = uintptr(gpus_capacity)
	_f.ints[2] = uintptr(gpus_element_bytes)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(gpus)
	return int64(_f.ret)
}

// 台帳が出す GPU のうち、Vulkan のドライバーの実装が受け持ったものを gpus に書き、全部の数を返す。実装は初めて要る時に
// 読み込み、一つの実装をプロセスに一度だけ読み込む。実装が契約を満たさないか受け持たなかった GPU は外し、二度と試さない。
// ただし実装がまだ無い時、記憶が足りない時、GPU のドライバーがまだ客を受けていない時は、次の一覧で聞き直す。呼ぶたびに
// 台帳を読み直すので、後から来た GPU は後の一覧に入る。
// ドライバーの実装の読み込み（init を走らせる）と、その関数の呼び出しを含むので、深さを決めない。
func GpuList(gpus []GpuInfo) (_v0 uint64, _err error) {
	for _i := range gpus {
		gpus[_i].Bytes = uint32(unsafe.Sizeof(gpus[_i]))
	}
	_r := n_gpu_list(unsafe.Pointer(unsafe.SliceData(gpus)), uint64(len(gpus)), uint64(unsafe.Sizeof(GpuInfo{})))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 台帳の装置 device の GPU の fence を作る。値は共有メモリー memory の offset（8 byte に揃う）の 64 bit の語。GPU が無ければ
// not_found、memory が RAM でなければ wrong_kind、位置が揃わないかメモリーの外なら invalid。
func n_gpu_fence_create(device uint32, memory Shared, offset uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_gpu_fence_create
	_f.ints[0] = uintptr(device)
	_f.ints[1] = uintptr(int64(memory))
	_f.ints[2] = uintptr(offset)
	_f.ints[3] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 台帳の装置 device の GPU の fence を作る。値は共有メモリー memory の offset（8 byte に揃う）の 64 bit の語。GPU が無ければ
// not_found、memory が RAM でなければ wrong_kind、位置が揃わないかメモリーの外なら invalid。
func GpuFenceCreate(device uint32, memory Shared, offset uint64) (_v0 GpuFence, _err error) {
	var _result GpuFence
	_r := n_gpu_fence_create(device, memory, offset, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// gpu_fence_create と同じで、共有メモリー failure_memory の failure_offset の 64 bit の語を失敗の語にする：その語が 0 でなく
// なると fence は失敗し、値はもう進まない。
func n_gpu_fence_create_with_failure(device uint32, memory Shared, offset uint64, failure_memory Shared, failure_offset uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_gpu_fence_create_with_failure
	_f.ints[0] = uintptr(device)
	_f.ints[1] = uintptr(int64(memory))
	_f.ints[2] = uintptr(offset)
	_f.ints[3] = uintptr(int64(failure_memory))
	_f.ints[4] = uintptr(failure_offset)
	_f.ints[5] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// gpu_fence_create と同じで、共有メモリー failure_memory の failure_offset の 64 bit の語を失敗の語にする：その語が 0 でなく
// なると fence は失敗し、値はもう進まない。
func GpuFenceCreateWithFailure(device uint32, memory Shared, offset uint64, failure_memory Shared, failure_offset uint64) (_v0 GpuFence, _err error) {
	var _result GpuFence
	_r := n_gpu_fence_create_with_failure(device, memory, offset, failure_memory, failure_offset, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// fence の値が value 以上になるまで until まで待つ。fence が失敗したか GPU が失われれば closed、プログラムが止められれば
// stopped。
func n_gpu_fence_wait(fence GpuFence, value uint64, until uint64) int64 {
	var _f contractFrame
	_f.fn = _n_gpu_fence_wait
	_f.ints[0] = uintptr(int64(fence))
	_f.ints[1] = uintptr(value)
	_f.ints[2] = uintptr(until)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// fence の値が value 以上になるまで until まで待つ。fence が失敗したか GPU が失われれば closed、プログラムが止められれば
// stopped。
func GpuFenceWait(fence GpuFence, value uint64, until uint64) (_err error) {
	_r := n_gpu_fence_wait(fence, value, until)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// fence の値 value の一点を作る。複数の fence やほかの物と一緒に待つ時に使う。一点だけを待つなら gpu_fence_wait。
func n_gpu_fence_point(fence GpuFence, value uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_gpu_fence_point
	_f.ints[0] = uintptr(int64(fence))
	_f.ints[1] = uintptr(value)
	_f.ints[2] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// fence の値 value の一点を作る。複数の fence やほかの物と一緒に待つ時に使う。一点だけを待つなら gpu_fence_wait。
func GpuFencePoint(fence GpuFence, value uint64) (_v0 GpuPoint, _err error) {
	var _result GpuPoint
	_r := n_gpu_fence_point(fence, value, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// buffer の値を value に書く。GPU が失われていれば closed。
func n_gpu_buffer_info(buffer GpuBuffer, value unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_gpu_buffer_info
	_f.ints[0] = uintptr(int64(buffer))
	_f.ints[1] = uintptr(value)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(value)
	return int64(_f.ret)
}

// buffer の値を value に書く。GPU が失われていれば closed。
func GpuBufferInfo(buffer GpuBuffer, value *GpuBufferValue) (_err error) {
	if value != nil {
		value.Bytes = uint32(unsafe.Sizeof(*value))
	}
	_r := n_gpu_buffer_info(buffer, unsafe.Pointer(value))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 窓 window（UI のライブラリーの窓の番号）へ出す VkSurfaceKHR を作り、その値を返す。instance は VkInstance の番地。窓は
// プログラムのもののままで、surface より後に閉じる。放すのは vkDestroySurfaceKHR。窓の大きさが変わると、その surface の
// swapchain は VK_ERROR_OUT_OF_DATE_KHR を返すので、作り直す。window が窓の番号の範囲に無ければ invalid。
func n_vulkan_surface_create(instance uint64, window uint32) int64 {
	var _f contractFrame
	_f.fn = _n_vulkan_surface_create
	_f.ints[0] = uintptr(instance)
	_f.ints[1] = uintptr(window)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 窓 window（UI のライブラリーの窓の番号）へ出す VkSurfaceKHR を作り、その値を返す。instance は VkInstance の番地。窓は
// プログラムのもののままで、surface より後に閉じる。放すのは vkDestroySurfaceKHR。窓の大きさが変わると、その surface の
// swapchain は VK_ERROR_OUT_OF_DATE_KHR を返すので、作り直す。window が窓の番号の範囲に無ければ invalid。
func VulkanSurfaceCreate(instance uint64, window uint32) (_v0 uint64, _err error) {
	_r := n_vulkan_surface_create(instance, window)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 実装の読み込み：読むために開いた文書 document のライブラリーを、そのイメージが提供するプロバイダーをほかのイメージの
// 要求に使わない形でこのプロセスへ読み込み、init を済ませて image に書く。ライブラリーの要求は表 table（負はプロセスの
// 表）で結ぶ。同じ文書を同じ結び付けで読み込めば同じイメージになり、イメージはプロセスの終わりまで残る。イメージが
// provider の major を minor 以上の版で提供しなければ wrong_generation で、何も読み込まない。SINGLE のプロバイダーを提供する
// イメージは読み込まない。実行できる記憶を新しく作る権利が要る。init の待ちの輪は init_cycle。結び付けの失敗の中身は
// image_failure で読む。
func n_image_load(document Document, table Handle, provider unsafe.Pointer, provider_bytes uint64, major uint32, minor uint32, image unsafe.Pointer) int64 {
	var _f contractFrame
	var _stack [1]uintptr
	_f.fn = _n_image_load
	_f.ints[0] = uintptr(int64(document))
	_f.ints[1] = uintptr(int64(table))
	_f.ints[2] = uintptr(provider)
	_f.ints[3] = uintptr(provider_bytes)
	_f.ints[4] = uintptr(major)
	_f.ints[5] = uintptr(minor)
	_stack[0] = uintptr(image)
	_f.stack = unsafe.Pointer(&_stack[0])
	_f.words = 1
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(provider)
	runtime.KeepAlive(image)
	return int64(_f.ret)
}

// 実装の読み込み：読むために開いた文書 document のライブラリーを、そのイメージが提供するプロバイダーをほかのイメージの
// 要求に使わない形でこのプロセスへ読み込み、init を済ませて image に書く。ライブラリーの要求は表 table（負はプロセスの
// 表）で結ぶ。同じ文書を同じ結び付けで読み込めば同じイメージになり、イメージはプロセスの終わりまで残る。イメージが
// provider の major を minor 以上の版で提供しなければ wrong_generation で、何も読み込まない。SINGLE のプロバイダーを提供する
// イメージは読み込まない。実行できる記憶を新しく作る権利が要る。init の待ちの輪は init_cycle。結び付けの失敗の中身は
// image_failure で読む。
func ImageLoad(document Document, table Handle, provider string, major uint32, minor uint32, image *Image) (_err error) {
	if image != nil {
		image.Bytes = uint32(unsafe.Sizeof(*image))
	}
	_r := n_image_load(document, table, unsafe.Pointer(unsafe.StringData(provider)), uint64(len(provider)), major, minor, unsafe.Pointer(image))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 依存の読み込み：image_load と同じだが、イメージのプロバイダーをほかのイメージの要求にも使い、契約の版は照らさない。
// 文書はライブラリーか、ドライバー（.NDRV。DDK のホストが読み、入口は image の entry）のイメージ。
func n_image_load_dependency(document Document, table Handle, image unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_image_load_dependency
	_f.ints[0] = uintptr(int64(document))
	_f.ints[1] = uintptr(int64(table))
	_f.ints[2] = uintptr(image)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(image)
	return int64(_f.ret)
}

// 依存の読み込み：image_load と同じだが、イメージのプロバイダーをほかのイメージの要求にも使い、契約の版は照らさない。
// 文書はライブラリーか、ドライバー（.NDRV。DDK のホストが読み、入口は image の entry）のイメージ。
func ImageLoadDependency(document Document, table Handle, image *Image) (_err error) {
	if image != nil {
		image.Bytes = uint32(unsafe.Sizeof(*image))
	}
	_r := n_image_load_dependency(document, table, unsafe.Pointer(image))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 拡張ポイントからの読み込み：今のマシンの世代、続けてこのプロセスの利用者の世代の順に、拡張ポイント point と major と
// 鍵 key で実装を引き、そのパッケージの表で image_load の形で読み込む。世代の検証を通った文書なので、実行できる記憶を
// 新しく作る権利は要らない。実装が無ければ not_found。
func n_extension_load(point unsafe.Pointer, point_bytes uint64, major uint32, key unsafe.Pointer, key_bytes uint64, image unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_extension_load
	_f.ints[0] = uintptr(point)
	_f.ints[1] = uintptr(point_bytes)
	_f.ints[2] = uintptr(major)
	_f.ints[3] = uintptr(key)
	_f.ints[4] = uintptr(key_bytes)
	_f.ints[5] = uintptr(image)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(point)
	runtime.KeepAlive(key)
	runtime.KeepAlive(image)
	return int64(_f.ret)
}

// 拡張ポイントからの読み込み：今のマシンの世代、続けてこのプロセスの利用者の世代の順に、拡張ポイント point と major と
// 鍵 key で実装を引き、そのパッケージの表で image_load の形で読み込む。世代の検証を通った文書なので、実行できる記憶を
// 新しく作る権利は要らない。実装が無ければ not_found。
func ExtensionLoad(point string, major uint32, key string, image *Image) (_err error) {
	if image != nil {
		image.Bytes = uint32(unsafe.Sizeof(*image))
	}
	_r := n_extension_load(unsafe.Pointer(unsafe.StringData(point)), uint64(len(point)), major, unsafe.Pointer(unsafe.StringData(key)), uint64(len(key)), unsafe.Pointer(image))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 呼んだスレッドの最後の結び付けの失敗：最後に呼んだ image_load、image_load_dependency、extension_load、app_launch、
// run_wait が結び付けで失敗していれば、その理由。成功したか、結び付けでない理由で失敗していれば not_found。
func n_image_failure(failure unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_image_failure
	_f.ints[0] = uintptr(failure)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(failure)
	return int64(_f.ret)
}

// 呼んだスレッドの最後の結び付けの失敗：最後に呼んだ image_load、image_load_dependency、extension_load、app_launch、
// run_wait が結び付けで失敗していれば、その理由。成功したか、結び付けでない理由で失敗していれば not_found。
func ImageFailure(failure *LinkFailure) (_err error) {
	if failure != nil {
		failure.Bytes = uint32(unsafe.Sizeof(*failure))
	}
	_r := n_image_failure(unsafe.Pointer(failure))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 読むために開いたライブラリーの文書の全部のプロバイダーを下の表 under に重ねた、変わらない結び付けの表。image_load の
// table に渡し、拡張に同梱した私的な依存を呼ぶ側の表で結ぶ。OS の印を持つ項を置き換える文書があれば denied、同じ名前と
// major を二つの文書が提供するか、下の表の文書の一部のプロバイダーだけを置き換えれば invalid。
func n_binding_table_create(under BindingUnder, documents unsafe.Pointer, documents_count uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_binding_table_create
	_f.ints[0] = uintptr(under)
	_f.ints[1] = uintptr(documents)
	_f.ints[2] = uintptr(documents_count)
	_f.ints[3] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(documents)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 読むために開いたライブラリーの文書の全部のプロバイダーを下の表 under に重ねた、変わらない結び付けの表。image_load の
// table に渡し、拡張に同梱した私的な依存を呼ぶ側の表で結ぶ。OS の印を持つ項を置き換える文書があれば denied、同じ名前と
// major を二つの文書が提供するか、下の表の文書の一部のプロバイダーだけを置き換えれば invalid。
func BindingTableCreate(under BindingUnder, documents []Document) (_v0 Binding, _err error) {
	var _result Binding
	_r := n_binding_table_create(under, unsafe.Pointer(unsafe.SliceData(documents)), uint64(len(documents)), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 読むために開いた文書と同じ中身（文書と版）のイメージをマップしているアプリのうち、呼ぶ側の身元が届くものの識別子を
// ids の容量まで書き、全部の数を返す（更新の後に古い版を使い続けているアプリの一覧）。
func n_image_users(document Document, ids unsafe.Pointer, ids_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_image_users
	_f.ints[0] = uintptr(int64(document))
	_f.ints[1] = uintptr(ids)
	_f.ints[2] = uintptr(ids_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(ids)
	return int64(_f.ret)
}

// 読むために開いた文書と同じ中身（文書と版）のイメージをマップしているアプリのうち、呼ぶ側の身元が届くものの識別子を
// ids の容量まで書き、全部の数を返す（更新の後に古い版を使い続けているアプリの一覧）。
func ImageUsers(document Document, ids []uint64) (_v0 uint64, _err error) {
	_r := n_image_users(document, unsafe.Pointer(unsafe.SliceData(ids)), uint64(len(ids)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// ベースが base のイメージの、プロバイダー provider のエクスポート name の番地（転送のエクスポートは行き先の番地）。
// provider が空なら、イメージの中を名前だけで引き、名前が二つのプロバイダーにあれば invalid（無いことと分け、呼ぶ側が
// provider を名指して引き直せるようにする）。nocturne.abi のシンボルは返さない。
func n_image_symbol(base uint64, provider unsafe.Pointer, provider_bytes uint64, name unsafe.Pointer, name_bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_image_symbol
	_f.ints[0] = uintptr(base)
	_f.ints[1] = uintptr(provider)
	_f.ints[2] = uintptr(provider_bytes)
	_f.ints[3] = uintptr(name)
	_f.ints[4] = uintptr(name_bytes)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(provider)
	runtime.KeepAlive(name)
	return int64(_f.ret)
}

// ベースが base のイメージの、プロバイダー provider のエクスポート name の番地（転送のエクスポートは行き先の番地）。
// provider が空なら、イメージの中を名前だけで引き、名前が二つのプロバイダーにあれば invalid（無いことと分け、呼ぶ側が
// provider を名指して引き直せるようにする）。nocturne.abi のシンボルは返さない。
func ImageSymbol(base uint64, provider string, name string) (_v0 uint64, _err error) {
	_r := n_image_symbol(base, unsafe.Pointer(unsafe.StringData(provider)), uint64(len(provider)), unsafe.Pointer(unsafe.StringData(name)), uint64(len(name)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// address を含むイメージ（エントリーイメージも）。どのイメージにも無ければ not_found。ロックを取らず、どのスレッドの
// どこからでも待たない（巻き戻し、落ちた時の報告、締め切りのスレッドが使う）。
func n_image_for_address(address uint64, image unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_image_for_address
	_f.ints[0] = uintptr(address)
	_f.ints[1] = uintptr(image)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(image)
	return int64(_f.ret)
}

// address を含むイメージ（エントリーイメージも）。どのイメージにも無ければ not_found。ロックを取らず、どのスレッドの
// どこからでも待たない（巻き戻し、落ちた時の報告、締め切りのスレッドが使う）。
func ImageForAddress(address uint64, image *Image) (_err error) {
	if image != nil {
		image.Bytes = uint32(unsafe.Sizeof(*image))
	}
	_r := n_image_for_address(address, unsafe.Pointer(image))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// プロセスの中の、SINGLE の名前 name と major の組の提供者のイメージ。組が SINGLE でないか、提供者が無ければ not_found。
func n_image_for_provider(name unsafe.Pointer, name_bytes uint64, major uint32, image unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_image_for_provider
	_f.ints[0] = uintptr(name)
	_f.ints[1] = uintptr(name_bytes)
	_f.ints[2] = uintptr(major)
	_f.ints[3] = uintptr(image)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(name)
	runtime.KeepAlive(image)
	return int64(_f.ret)
}

// プロセスの中の、SINGLE の名前 name と major の組の提供者のイメージ。組が SINGLE でないか、提供者が無ければ not_found。
func ImageForProvider(name string, major uint32, image *Image) (_err error) {
	if image != nil {
		image.Bytes = uint32(unsafe.Sizeof(*image))
	}
	_r := n_image_for_provider(unsafe.Pointer(unsafe.StringData(name)), uint64(len(name)), major, unsafe.Pointer(image))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// ベースが base のイメージの全体の範囲 [base, base + span)。image_prepare に渡す。
func n_image_range(base uint64, range_ unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_image_range
	_f.ints[0] = uintptr(base)
	_f.ints[1] = uintptr(range_)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(range_)
	return int64(_f.ret)
}

// ベースが base のイメージの全体の範囲 [base, base + span)。image_prepare に渡す。
func ImageRange(base uint64, range_ *Range) (_err error) {
	_r := n_image_range(base, unsafe.Pointer(range_))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 締め切りのスレッドの前に、範囲の並びのページを作って固定する：CODE と CONSTANT、RELOCATED と DATA の私的なページ、DATA の
// 0 の部分と、それらをマップするページの表。新しく固定する頁は区画の固定できる量に数える。作る頁はアクセスと同じ道で
// 約束（memory_commit）の外の空きから取り、約束を持つほかの頁の frame を減らさない。固定できる量を超えるか、作る頁と
// その頁の表の frame が今空いていなければ no_memory で、何も固定しない。どれかのイメージの外の頁を含む範囲は invalid で、
// 何も固定しない。固定は image_release かプロセスの終わりまで続く。
func n_image_prepare(ranges unsafe.Pointer, ranges_count uint64) int64 {
	var _f contractFrame
	_f.fn = _n_image_prepare
	_f.ints[0] = uintptr(ranges)
	_f.ints[1] = uintptr(ranges_count)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(ranges)
	return int64(_f.ret)
}

// 締め切りのスレッドの前に、範囲の並びのページを作って固定する：CODE と CONSTANT、RELOCATED と DATA の私的なページ、DATA の
// 0 の部分と、それらをマップするページの表。新しく固定する頁は区画の固定できる量に数える。作る頁はアクセスと同じ道で
// 約束（memory_commit）の外の空きから取り、約束を持つほかの頁の frame を減らさない。固定できる量を超えるか、作る頁と
// その頁の表の frame が今空いていなければ no_memory で、何も固定しない。どれかのイメージの外の頁を含む範囲は invalid で、
// 何も固定しない。固定は image_release かプロセスの終わりまで続く。
func ImagePrepare(ranges []Range) (_err error) {
	_r := n_image_prepare(unsafe.Pointer(unsafe.SliceData(ranges)), uint64(len(ranges)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 範囲を順に解く。固定していないページを含む範囲で invalid を返し、それより前の範囲は解けたままにする。
func n_image_release(ranges unsafe.Pointer, ranges_count uint64) int64 {
	var _f contractFrame
	_f.fn = _n_image_release
	_f.ints[0] = uintptr(ranges)
	_f.ints[1] = uintptr(ranges_count)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(ranges)
	return int64(_f.ret)
}

// 範囲を順に解く。固定していないページを含む範囲で invalid を返し、それより前の範囲は解けたままにする。
func ImageRelease(ranges []Range) (_err error) {
	_r := n_image_release(unsafe.Pointer(unsafe.SliceData(ranges)), uint64(len(ranges)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// プロセスの振る舞いの版：プログラムのイメージが name の major を要求していれば、組んだ時の minor。要求していなければ、
// プロセスの SINGLE の提供者の minor。どちらでもなければ not_found。
func n_process_built(name unsafe.Pointer, name_bytes uint64, major uint32) int64 {
	var _f contractFrame
	_f.fn = _n_process_built
	_f.ints[0] = uintptr(name)
	_f.ints[1] = uintptr(name_bytes)
	_f.ints[2] = uintptr(major)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(name)
	return int64(_f.ret)
}

// プロセスの振る舞いの版：プログラムのイメージが name の major を要求していれば、組んだ時の minor。要求していなければ、
// プロセスの SINGLE の提供者の minor。どちらでもなければ not_found。
func ProcessBuilt(name string, major uint32) (_v0 uint32, _err error) {
	_r := n_process_built(unsafe.Pointer(unsafe.StringData(name)), uint64(len(name)), major)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint32(_r)
	return
}

// プロセスに結んだ、SINGLE の name の major の提供者（中核のライブラリーなど）の minor。無ければ not_found。新しい欄と列挙の
// 値を使う前に、使う側が確かめる。
func n_provider_minor(name unsafe.Pointer, name_bytes uint64, major uint32) int64 {
	var _f contractFrame
	_f.fn = _n_provider_minor
	_f.ints[0] = uintptr(name)
	_f.ints[1] = uintptr(name_bytes)
	_f.ints[2] = uintptr(major)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(name)
	return int64(_f.ret)
}

// プロセスに結んだ、SINGLE の name の major の提供者（中核のライブラリーなど）の minor。無ければ not_found。新しい欄と列挙の
// 値を使う前に、使う側が確かめる。
func ProviderMinor(name string, major uint32) (_v0 uint32, _err error) {
	_r := n_provider_minor(unsafe.Pointer(unsafe.StringData(name)), uint64(len(name)), major)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint32(_r)
	return
}

// つながっている入力の装置の一覧を取る。
func n_input_devices(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_input_devices
	_f.ints[0] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// つながっている入力の装置の一覧を取る。
func InputDevices() (_v0 InputDeviceList, _err error) {
	var _result InputDeviceList
	_r := n_input_devices(unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 一覧の項の数。
func n_input_device_list_count(list InputDeviceList) uint64 {
	var _f contractFrame
	_f.fn = _n_input_device_list_count
	_f.ints[0] = uintptr(list)
	contractRawCall(unsafe.Pointer(&_f))
	return uint64(_f.ret)
}

// 一覧の項の数。
func InputDeviceListCount(list InputDeviceList) (_v0 uint64) {
	_r := n_input_device_list_count(list)
	_v0 = _r
	return
}

// 一覧の index の項を item に書く。index が数を超えれば not_found。
func n_input_device_list_item(list InputDeviceList, index uint64, item unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_input_device_list_item
	_f.ints[0] = uintptr(list)
	_f.ints[1] = uintptr(index)
	_f.ints[2] = uintptr(item)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(item)
	return int64(_f.ret)
}

// 一覧の index の項を item に書く。index が数を超えれば not_found。
func InputDeviceListItem(list InputDeviceList, index uint64, item *InputDevice) (_err error) {
	if item != nil {
		item.Bytes = uint32(unsafe.Sizeof(*item))
	}
	_r := n_input_device_list_item(list, index, unsafe.Pointer(item))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 一覧のうち装置の番号が device の項の index。無ければ not_found。
func n_input_device_list_find(list InputDeviceList, device uint32) int64 {
	var _f contractFrame
	_f.fn = _n_input_device_list_find
	_f.ints[0] = uintptr(list)
	_f.ints[1] = uintptr(device)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 一覧のうち装置の番号が device の項の index。無ければ not_found。
func InputDeviceListFind(list InputDeviceList, device uint32) (_v0 uint64, _err error) {
	_r := n_input_device_list_find(list, device)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 一覧を放す。
func n_input_device_list_release(list InputDeviceList) {
	var _f contractFrame
	_f.fn = _n_input_device_list_release
	_f.ints[0] = uintptr(list)
	contractCall(unsafe.Pointer(&_f))
}

// 一覧を放す。
func InputDeviceListRelease(list InputDeviceList) {
	n_input_device_list_release(list)
}

// 今の言語と書式。
func n_locale_now(locale unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_locale_now
	_f.ints[0] = uintptr(locale)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(locale)
	return int64(_f.ret)
}

// 今の言語と書式。
func LocaleNow(locale *Locale) (_err error) {
	if locale != nil {
		locale.Bytes = uint32(unsafe.Sizeof(*locale))
	}
	_r := n_locale_now(unsafe.Pointer(locale))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 今の言語。
func n_language_now() Language {
	var _f contractFrame
	_f.fn = _n_language_now
	contractCall(unsafe.Pointer(&_f))
	return Language(uint32(_f.ret))
}

// 今の言語。
func LanguageNow() (_v0 Language) {
	_r := n_language_now()
	_v0 = _r
	return
}

// 言語の BCP 47 の主言語の副タグ（RFC 5646 の 2.2.1）："ja"、"en"。全部の byte の数を返す。
func n_language_subtag(language Language, subtag unsafe.Pointer, subtag_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_language_subtag
	_f.ints[0] = uintptr(language)
	_f.ints[1] = uintptr(subtag)
	_f.ints[2] = uintptr(subtag_capacity)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(subtag)
	return int64(_f.ret)
}

// 言語の BCP 47 の主言語の副タグ（RFC 5646 の 2.2.1）："ja"、"en"。全部の byte の数を返す。
func LanguageSubtag(language Language, subtag []byte) (_v0 uint64, _err error) {
	_r := n_language_subtag(language, unsafe.Pointer(unsafe.SliceData(subtag)), uint64(len(subtag)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 言語か書式の世代：変わるたびに増える。呼ぶと届いた見張りの知らせを取り、受け取れる状態を解く。
func n_locale_generation() uint64 {
	var _f contractFrame
	_f.fn = _n_locale_generation
	contractCall(unsafe.Pointer(&_f))
	return uint64(_f.ret)
}

// 言語か書式の世代：変わるたびに増える。呼ぶと届いた見張りの知らせを取り、受け取れる状態を解く。
func LocaleGeneration() (_v0 uint64) {
	_r := n_locale_generation()
	_v0 = _r
	return
}

// 言語か書式が変わると受け取れる（receivable）チャネル。プロセスに一つで、閉じない。
func n_language_watch(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_language_watch
	_f.ints[0] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 言語か書式が変わると受け取れる（receivable）チャネル。プロセスに一つで、閉じない。
func LanguageWatch() (_v0 Channel, _err error) {
	var _result Channel
	_r := n_language_watch(unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 短い日付："2026/11/07"、"11/07/2026"、"07/11/2026"。書いた文の全部の byte の数を返す（下の書式も同じ）。
func n_locale_date(date unsafe.Pointer, text unsafe.Pointer, text_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_locale_date
	_f.ints[0] = uintptr(date)
	_f.ints[1] = uintptr(text)
	_f.ints[2] = uintptr(text_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(date)
	runtime.KeepAlive(text)
	return int64(_f.ret)
}

// 短い日付："2026/11/07"、"11/07/2026"、"07/11/2026"。書いた文の全部の byte の数を返す（下の書式も同じ）。
func LocaleDate(date *CalendarTime, text []byte) (_v0 uint64, _err error) {
	_r := n_locale_date(unsafe.Pointer(date), unsafe.Pointer(unsafe.SliceData(text)), uint64(len(text)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 時刻："21:05"、"午後 9:05"、"9:05 PM"。seconds が 1 なら秒も書く。
func n_locale_time(date unsafe.Pointer, seconds uint8, text unsafe.Pointer, text_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_locale_time
	_f.ints[0] = uintptr(date)
	_f.ints[1] = uintptr(seconds)
	_f.ints[2] = uintptr(text)
	_f.ints[3] = uintptr(text_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(date)
	runtime.KeepAlive(text)
	return int64(_f.ret)
}

// 時刻："21:05"、"午後 9:05"、"9:05 PM"。seconds が 1 なら秒も書く。
func LocaleTime(date *CalendarTime, seconds bool, text []byte) (_v0 uint64, _err error) {
	var _b1 uint8
	if seconds {
		_b1 = 1
	}
	_r := n_locale_time(unsafe.Pointer(date), _b1, unsafe.Pointer(unsafe.SliceData(text)), uint64(len(text)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 曜日のある短い日付："11月7日（土）"、"Sat, Nov 7"。
func n_locale_day(date unsafe.Pointer, text unsafe.Pointer, text_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_locale_day
	_f.ints[0] = uintptr(date)
	_f.ints[1] = uintptr(text)
	_f.ints[2] = uintptr(text_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(date)
	runtime.KeepAlive(text)
	return int64(_f.ret)
}

// 曜日のある短い日付："11月7日（土）"、"Sat, Nov 7"。
func LocaleDay(date *CalendarTime, text []byte) (_v0 uint64, _err error) {
	_r := n_locale_day(unsafe.Pointer(date), unsafe.Pointer(unsafe.SliceData(text)), uint64(len(text)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 年と曜日の名の全部を持つ日付："2026年11月7日 土曜日"、"Saturday, November 7, 2026"、"Saturday, 7 November 2026"。
func n_locale_long_date(date unsafe.Pointer, text unsafe.Pointer, text_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_locale_long_date
	_f.ints[0] = uintptr(date)
	_f.ints[1] = uintptr(text)
	_f.ints[2] = uintptr(text_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(date)
	runtime.KeepAlive(text)
	return int64(_f.ret)
}

// 年と曜日の名の全部を持つ日付："2026年11月7日 土曜日"、"Saturday, November 7, 2026"、"Saturday, 7 November 2026"。
func LocaleLongDate(date *CalendarTime, text []byte) (_v0 uint64, _err error) {
	_r := n_locale_long_date(unsafe.Pointer(date), unsafe.Pointer(unsafe.SliceData(text)), uint64(len(text)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 地域と設定の桁の区切りで書いた整数。
func n_locale_number(value int64, text unsafe.Pointer, text_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_locale_number
	_f.ints[0] = uintptr(int64(value))
	_f.ints[1] = uintptr(text)
	_f.ints[2] = uintptr(text_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(text)
	return int64(_f.ret)
}

// 地域と設定の桁の区切りで書いた整数。
func LocaleNumber(value int64, text []byte) (_v0 uint64, _err error) {
	_r := n_locale_number(value, unsafe.Pointer(unsafe.SliceData(text)), uint64(len(text)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 既定の優先言語の一覧："ja" や "en-US,en"。
func n_locale_languages(text unsafe.Pointer, text_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_locale_languages
	_f.ints[0] = uintptr(text)
	_f.ints[1] = uintptr(text_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(text)
	return int64(_f.ret)
}

// 既定の優先言語の一覧："ja" や "en-US,en"。
func LocaleLanguages(text []byte) (_v0 uint64, _err error) {
	_r := n_locale_languages(unsafe.Pointer(unsafe.SliceData(text)), uint64(len(text)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 窓に出す結果コードの文を今の言語で（記録と CLI の行は result_text）。code は負でも正でもよい。
func n_locale_result(code int64, text unsafe.Pointer, text_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_locale_result
	_f.ints[0] = uintptr(int64(code))
	_f.ints[1] = uintptr(text)
	_f.ints[2] = uintptr(text_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(text)
	return int64(_f.ret)
}

// 窓に出す結果コードの文を今の言語で（記録と CLI の行は result_text）。code は負でも正でもよい。
func LocaleResult(code int64, text []byte) (_v0 uint64, _err error) {
	_r := n_locale_result(code, unsafe.Pointer(unsafe.SliceData(text)), uint64(len(text)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 結び付けの失敗（image_failure が読む）の文を今の言語で：理由と、持つ欄（要求を持っていたイメージ、プロバイダーと版、
// シンボル）。読み込みと起動が失敗した時に、窓と CLI の行に出す。
func n_locale_link_failure(failure unsafe.Pointer, text unsafe.Pointer, text_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_locale_link_failure
	_f.ints[0] = uintptr(failure)
	_f.ints[1] = uintptr(text)
	_f.ints[2] = uintptr(text_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(failure)
	runtime.KeepAlive(text)
	return int64(_f.ret)
}

// 結び付けの失敗（image_failure が読む）の文を今の言語で：理由と、持つ欄（要求を持っていたイメージ、プロバイダーと版、
// シンボル）。読み込みと起動が失敗した時に、窓と CLI の行に出す。
func LocaleLinkFailure(failure *LinkFailure, text []byte) (_v0 uint64, _err error) {
	if failure != nil {
		failure.Bytes = uint32(unsafe.Sizeof(*failure))
	}
	_r := n_locale_link_failure(unsafe.Pointer(failure), unsafe.Pointer(unsafe.SliceData(text)), uint64(len(text)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 今の言語の曜日の名（index は 0（日曜）〜6）。範囲の外は 0 byte。
func n_locale_weekday(index uint32, abbreviated uint8, text unsafe.Pointer, text_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_locale_weekday
	_f.ints[0] = uintptr(index)
	_f.ints[1] = uintptr(abbreviated)
	_f.ints[2] = uintptr(text)
	_f.ints[3] = uintptr(text_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(text)
	return int64(_f.ret)
}

// 今の言語の曜日の名（index は 0（日曜）〜6）。範囲の外は 0 byte。
func LocaleWeekday(index uint32, abbreviated bool, text []byte) (_v0 uint64, _err error) {
	var _b1 uint8
	if abbreviated {
		_b1 = 1
	}
	_r := n_locale_weekday(index, _b1, unsafe.Pointer(unsafe.SliceData(text)), uint64(len(text)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 今の言語の月の名（index は 0（1 月）〜11）。範囲の外は 0 byte。
func n_locale_month(index uint32, abbreviated uint8, text unsafe.Pointer, text_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_locale_month
	_f.ints[0] = uintptr(index)
	_f.ints[1] = uintptr(abbreviated)
	_f.ints[2] = uintptr(text)
	_f.ints[3] = uintptr(text_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(text)
	return int64(_f.ret)
}

// 今の言語の月の名（index は 0（1 月）〜11）。範囲の外は 0 byte。
func LocaleMonth(index uint32, abbreviated bool, text []byte) (_v0 uint64, _err error) {
	var _b1 uint8
	if abbreviated {
		_b1 = 1
	}
	_r := n_locale_month(index, _b1, unsafe.Pointer(unsafe.SliceData(text)), uint64(len(text)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 機械の今。
func n_machine_info(machine unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_machine_info
	_f.ints[0] = uintptr(machine)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(machine)
	return int64(_f.ret)
}

// 機械の今。
func MachineInfo(machine *Machine) (_err error) {
	if machine != nil {
		machine.Bytes = uint32(unsafe.Sizeof(*machine))
	}
	_r := n_machine_info(unsafe.Pointer(machine))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// CPU の数。
func n_cpu_info(processors unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_cpu_info
	_f.ints[0] = uintptr(processors)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(processors)
	return int64(_f.ret)
}

// CPU の数。
func CpuInfo(processors *Processors) (_err error) {
	if processors != nil {
		processors.Bytes = uint32(unsafe.Sizeof(*processors))
	}
	_r := n_cpu_info(unsafe.Pointer(processors))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 系の乱数の溜めから data を埋め、書いた byte の数を返す。
func n_random(data unsafe.Pointer, data_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_random
	_f.ints[0] = uintptr(data)
	_f.ints[1] = uintptr(data_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(data)
	return int64(_f.ret)
}

// 系の乱数の溜めから data を埋め、書いた byte の数を返す。
func Random(data []uint8) (_v0 uint64, _err error) {
	_r := n_random(unsafe.Pointer(unsafe.SliceData(data)), uint64(len(data)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// bytes の番地を align（0 か、頁以上の 2 の冪）の倍数に予約し、その番地を返す。access が none なら番地だけで、frame を
// 約束しない（空きの記憶より大きくてよい）。read と read_write は全体を commit する。
func n_memory_reserve(bytes uint64, align uint64, access MemoryAccess, options MemoryReserveOptions) int64 {
	var _f contractFrame
	_f.fn = _n_memory_reserve
	_f.ints[0] = uintptr(bytes)
	_f.ints[1] = uintptr(align)
	_f.ints[2] = uintptr(access)
	_f.ints[3] = uintptr(options)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// bytes の番地を align（0 か、頁以上の 2 の冪）の倍数に予約し、その番地を返す。access が none なら番地だけで、frame を
// 約束しない（空きの記憶より大きくてよい）。read と read_write は全体を commit する。
func MemoryReserve(bytes uint64, align uint64, access MemoryAccess, options MemoryReserveOptions) (_v0 uint64, _err error) {
	_r := n_memory_reserve(bytes, align, access, options)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 予約の中の頁に frame を約束する。frame は触れた時に付き、commit した頁に触れて記憶が足りずに終わることは無い。
// commit した頁を commit し直すと、中身を保って access だけが変わる。
func n_memory_commit(address uint64, bytes uint64, access MemoryAccess) int64 {
	var _f contractFrame
	_f.fn = _n_memory_commit
	_f.ints[0] = uintptr(address)
	_f.ints[1] = uintptr(bytes)
	_f.ints[2] = uintptr(access)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 予約の中の頁に frame を約束する。frame は触れた時に付き、commit した頁に触れて記憶が足りずに終わることは無い。
// commit した頁を commit し直すと、中身を保って access だけが変わる。
func MemoryCommit(address uint64, bytes uint64, access MemoryAccess) (_err error) {
	_r := n_memory_commit(address, bytes, access)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// frame と約束を返し、番地を残す（触れられない頁になり、次の commit で 0 の頁）。
func n_memory_decommit(address uint64, bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_memory_decommit
	_f.ints[0] = uintptr(address)
	_f.ints[1] = uintptr(bytes)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// frame と約束を返し、番地を残す（触れられない頁になり、次の commit で 0 の頁）。
func MemoryDecommit(address uint64, bytes uint64) (_err error) {
	_r := n_memory_decommit(address, bytes)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// commit した頁の access を変える（none も）。共有の写像では一つの写像の中で、その写像の access を越えない。
func n_memory_protect(address uint64, bytes uint64, access MemoryAccess) int64 {
	var _f contractFrame
	_f.fn = _n_memory_protect
	_f.ints[0] = uintptr(address)
	_f.ints[1] = uintptr(bytes)
	_f.ints[2] = uintptr(access)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// commit した頁の access を変える（none も）。共有の写像では一つの写像の中で、その写像の access を越えない。
func MemoryProtect(address uint64, bytes uint64, access MemoryAccess) (_err error) {
	_r := n_memory_protect(address, bytes, access)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// write_record の予約の頁のうち、前の reset の後に書かれた頁の bit を pages に置き（頁 i は pages[i / 64] の bit i % 64）、
// 範囲の全部の頁を表す語の数を返す。pages の容量を越える頁は読まず、reset もその分だけ効く。容量が 0 なら何も読まずに、
// reset は範囲の全部に効く。
func n_memory_written(address uint64, bytes uint64, pages unsafe.Pointer, pages_capacity uint64, options MemoryWrittenOptions) int64 {
	var _f contractFrame
	_f.fn = _n_memory_written
	_f.ints[0] = uintptr(address)
	_f.ints[1] = uintptr(bytes)
	_f.ints[2] = uintptr(pages)
	_f.ints[3] = uintptr(pages_capacity)
	_f.ints[4] = uintptr(options)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(pages)
	return int64(_f.ret)
}

// write_record の予約の頁のうち、前の reset の後に書かれた頁の bit を pages に置き（頁 i は pages[i / 64] の bit i % 64）、
// 範囲の全部の頁を表す語の数を返す。pages の容量を越える頁は読まず、reset もその分だけ効く。容量が 0 なら何も読まずに、
// reset は範囲の全部に効く。
func MemoryWritten(address uint64, bytes uint64, pages []uint64, options MemoryWrittenOptions) (_v0 uint64, _err error) {
	_r := n_memory_written(address, bytes, unsafe.Pointer(unsafe.SliceData(pages)), uint64(len(pages)), options)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 予約か共有の写像の全体を返す（一部は invalid）。
func n_memory_release(address uint64, bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_memory_release
	_f.ints[0] = uintptr(address)
	_f.ints[1] = uintptr(bytes)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 予約か共有の写像の全体を返す（一部は invalid）。
func MemoryRelease(address uint64, bytes uint64) (_err error) {
	_r := n_memory_release(address, bytes)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// アプリの番地の空間の終わり（含まない）：このプロセスの記憶と写像の番地はどれもこれより下。機械と系が決める値で、
// 番地の幅を要るプログラムはここから読み、定数で持たない。
func n_memory_address_end() uint64 {
	var _f contractFrame
	_f.fn = _n_memory_address_end
	contractRawCall(unsafe.Pointer(&_f))
	return uint64(_f.ret)
}

// アプリの番地の空間の終わり（含まない）：このプロセスの記憶と写像の番地はどれもこれより下。機械と系が決める値で、
// 番地の幅を要るプログラムはここから読み、定数で持たない。
func MemoryAddressEnd() (_v0 uint64) {
	_r := n_memory_address_end()
	_v0 = _r
	return
}

// ヒープ（malloc）の量：heap はヒープが持つ予約の byte、used は確保されたブロックの byte。
func n_heap_usage(heap unsafe.Pointer, used unsafe.Pointer) {
	var _f contractFrame
	_f.fn = _n_heap_usage
	_f.ints[0] = uintptr(heap)
	_f.ints[1] = uintptr(used)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(heap)
	runtime.KeepAlive(used)
}

// ヒープ（malloc）の量：heap はヒープが持つ予約の byte、used は確保されたブロックの byte。
func HeapUsage() (_v0 uint64, _v1 uint64) {
	var _o0 uint64
	var _o1 uint64
	n_heap_usage(unsafe.Pointer(&_o0), unsafe.Pointer(&_o1))
	_v0 = _o0
	_v1 = _o1
	return
}

// none で取ってどの頁も commit していない予約の全体をコードの領域にする。それからは予約の頁に memory_ の関数を使えない。
// ハンドルはほかのアプリへ渡せない。実行できる記憶を新しく作る権利が要る。
func n_code_create(reservation uint64, bytes uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_code_create
	_f.ints[0] = uintptr(reservation)
	_f.ints[1] = uintptr(bytes)
	_f.ints[2] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// none で取ってどの頁も commit していない予約の全体をコードの領域にする。それからは予約の頁に memory_ の関数を使えない。
// ハンドルはほかのアプリへ渡せない。実行できる記憶を新しく作る権利が要る。
func CodeCreate(reservation uint64, bytes uint64) (_v0 Code, _err error) {
	var _result Code
	_r := n_code_create(reservation, bytes, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// このプロセスがコードの領域を作れるか：実行できる記憶を新しく作る権利を持つか。持たなければ code_create と code_place は
// denied で断る。問いだけで、領域も予約も作らない。
func n_code_allowed() uint8 {
	var _f contractFrame
	_f.fn = _n_code_allowed
	contractCall(unsafe.Pointer(&_f))
	return uint8(_f.ret)
}

// このプロセスがコードの領域を作れるか：実行できる記憶を新しく作る権利を持つか。持たなければ code_create と code_place は
// denied で断る。問いだけで、領域も予約も作らない。
func CodeAllowed() (_v0 bool) {
	_r := n_code_allowed()
	_v0 = _r != 0
	return
}

// 区画の中身を領域の新しい頁へコピーする。入れた頁は外すまで変わらない。区画の頁に前の入れが残っていれば invalid。
func n_code_install(code Code, segments unsafe.Pointer, segments_count uint64, tables unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_code_install
	_f.ints[0] = uintptr(int64(code))
	_f.ints[1] = uintptr(segments)
	_f.ints[2] = uintptr(segments_count)
	_f.ints[3] = uintptr(tables)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(segments)
	runtime.KeepAlive(tables)
	return int64(_f.ret)
}

// 区画の中身を領域の新しい頁へコピーする。入れた頁は外すまで変わらない。区画の頁に前の入れが残っていれば invalid。
func CodeInstall(code Code, segments []CodeSegment, tables *CodeTables) (_err error) {
	if tables != nil {
		tables.Bytes = uint32(unsafe.Sizeof(*tables))
	}
	_r := n_code_install(code, unsafe.Pointer(unsafe.SliceData(segments)), uint64(len(segments)), unsafe.Pointer(tables))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// [offset, offset + bytes) の入れを外す。入れの一部だけにかかれば invalid。ハンドルを閉じると全部が外れて予約が返る。
func n_code_remove(code Code, offset uint64, bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_code_remove
	_f.ints[0] = uintptr(int64(code))
	_f.ints[1] = uintptr(offset)
	_f.ints[2] = uintptr(bytes)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// [offset, offset + bytes) の入れを外す。入れの一部だけにかかれば invalid。ハンドルを閉じると全部が外れて予約が返る。
func CodeRemove(code Code, offset uint64, bytes uint64) (_err error) {
	_r := n_code_remove(code, offset, bytes)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// content を、それだけを持つ新しいコードの領域へ text の区画として入れ、番地を address に書く。content は自分の番地に
// 依らないこと（中の参照は命令の番地からの差か、外の番地だけ）。閉じると入れと予約が返る。
func n_code_place(content unsafe.Pointer, content_count uint64, address unsafe.Pointer, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_code_place
	_f.ints[0] = uintptr(content)
	_f.ints[1] = uintptr(content_count)
	_f.ints[2] = uintptr(address)
	_f.ints[3] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(content)
	runtime.KeepAlive(address)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// content を、それだけを持つ新しいコードの領域へ text の区画として入れ、番地を address に書く。content は自分の番地に
// 依らないこと（中の参照は命令の番地からの差か、外の番地だけ）。閉じると入れと予約が返る。
func CodePlace(content []uint8) (_v0 Code, _v1 uint64, _err error) {
	var _o2 uint64
	var _result Code
	_r := n_code_place(unsafe.Pointer(unsafe.SliceData(content)), uint64(len(content)), unsafe.Pointer(&_o2), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	_v1 = _o2
	return
}

// bytes の共有のページを作る。ハンドルはチャネルの添え物（channel_send）でだけほかのアプリへ渡る。写像はハンドルを
// 閉じた後もページを持ち、写像の全体の memory_release で終わる。
func n_shared_create(bytes uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_shared_create
	_f.ints[0] = uintptr(bytes)
	_f.ints[1] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// bytes の共有のページを作る。ハンドルはチャネルの添え物（channel_send）でだけほかのアプリへ渡る。写像はハンドルを
// 閉じた後もページを持ち、写像の全体の memory_release で終わる。
func SharedCreate(bytes uint64) (_v0 Shared, _err error) {
	var _result Shared
	_r := n_shared_create(bytes, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// shared_create と同じだが、頁はどのマップする側が初めて触れても 0 で埋まる。
func n_shared_reserve(bytes uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_shared_reserve
	_f.ints[0] = uintptr(bytes)
	_f.ints[1] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// shared_create と同じだが、頁はどのマップする側が初めて触れても 0 で埋まる。
func SharedReserve(bytes uint64) (_v0 Shared, _err error) {
	var _result Shared
	_r := n_shared_reserve(bytes, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 全部のページ（bytes は頁へ切り上げた大きさ）を read か read_write でマップし、マップした番地を返す。
func n_shared_map(shared Shared, bytes uint64, access MemoryAccess) int64 {
	var _f contractFrame
	_f.fn = _n_shared_map
	_f.ints[0] = uintptr(int64(shared))
	_f.ints[1] = uintptr(bytes)
	_f.ints[2] = uintptr(access)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 全部のページ（bytes は頁へ切り上げた大きさ）を read か read_write でマップし、マップした番地を返す。
func SharedMap(shared Shared, bytes uint64, access MemoryAccess) (_v0 uint64, _err error) {
	_r := n_shared_map(shared, bytes, access)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// text の住所を ip に読む。IPv4 は 10 進の四つの数（RFC 3986 の dec-octet、先頭の 0 は不可）、IPv6 は RFC 4291 の 2.2 の
// 形（:: の省略、末尾の IPv4）。範囲のある住所の後ろの "%" と adapter の id か名前は zone になる（RFC 4007 の 11。ほかの
// 住所の zone は捨てる）。住所の文字でなければ invalid。
func n_net_ip_parse(text unsafe.Pointer, text_bytes uint64, ip unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_net_ip_parse
	_f.ints[0] = uintptr(text)
	_f.ints[1] = uintptr(text_bytes)
	_f.ints[2] = uintptr(ip)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(text)
	runtime.KeepAlive(ip)
	return int64(_f.ret)
}

// text の住所を ip に読む。IPv4 は 10 進の四つの数（RFC 3986 の dec-octet、先頭の 0 は不可）、IPv6 は RFC 4291 の 2.2 の
// 形（:: の省略、末尾の IPv4）。範囲のある住所の後ろの "%" と adapter の id か名前は zone になる（RFC 4007 の 11。ほかの
// 住所の zone は捨てる）。住所の文字でなければ invalid。
func NetIpParse(text string, ip *NetIp) (_err error) {
	_r := n_net_ip_parse(unsafe.Pointer(unsafe.StringData(text)), uint64(len(text)), unsafe.Pointer(ip))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// ip を文字にして text に容量まで書き、全部の byte の数を返す。IPv6 は RFC 5952 の 4 の形、IPv4-mapped は 5 の混合の形、
// zone があれば "%" と id を付ける。family が any なら "*"。
func n_net_ip_format(ip unsafe.Pointer, text unsafe.Pointer, text_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_net_ip_format
	_f.ints[0] = uintptr(ip)
	_f.ints[1] = uintptr(text)
	_f.ints[2] = uintptr(text_capacity)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(ip)
	runtime.KeepAlive(text)
	return int64(_f.ret)
}

// ip を文字にして text に容量まで書き、全部の byte の数を返す。IPv6 は RFC 5952 の 4 の形、IPv4-mapped は 5 の混合の形、
// zone があれば "%" と id を付ける。family が any なら "*"。
func NetIpFormat(ip *NetIp, text []byte) (_v0 uint64, _err error) {
	_r := n_net_ip_format(unsafe.Pointer(ip), unsafe.Pointer(unsafe.SliceData(text)), uint64(len(text)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// text の住所と port を endpoint に読む："a.b.c.d"、"a.b.c.d:port"、"[v6]"、"[v6]:port"、括弧の無い v6（port なし）。
// port が無ければ default_port。zone の "%25"（RFC 6874）も読む。
func n_net_endpoint_parse(text unsafe.Pointer, text_bytes uint64, default_port uint16, endpoint unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_net_endpoint_parse
	_f.ints[0] = uintptr(text)
	_f.ints[1] = uintptr(text_bytes)
	_f.ints[2] = uintptr(default_port)
	_f.ints[3] = uintptr(endpoint)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(text)
	runtime.KeepAlive(endpoint)
	return int64(_f.ret)
}

// text の住所と port を endpoint に読む："a.b.c.d"、"a.b.c.d:port"、"[v6]"、"[v6]:port"、括弧の無い v6（port なし）。
// port が無ければ default_port。zone の "%25"（RFC 6874）も読む。
func NetEndpointParse(text string, default_port uint16, endpoint *NetEndpoint) (_err error) {
	_r := n_net_endpoint_parse(unsafe.Pointer(unsafe.StringData(text)), uint64(len(text)), default_port, unsafe.Pointer(endpoint))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// endpoint を "a.b.c.d:port" か "[v6]:port" にして text に容量まで書き、全部の byte の数を返す。
func n_net_endpoint_format(endpoint unsafe.Pointer, text unsafe.Pointer, text_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_net_endpoint_format
	_f.ints[0] = uintptr(endpoint)
	_f.ints[1] = uintptr(text)
	_f.ints[2] = uintptr(text_capacity)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(endpoint)
	runtime.KeepAlive(text)
	return int64(_f.ret)
}

// endpoint を "a.b.c.d:port" か "[v6]:port" にして text に容量まで書き、全部の byte の数を返す。
func NetEndpointFormat(endpoint *NetEndpoint, text []byte) (_v0 uint64, _err error) {
	_r := n_net_endpoint_format(unsafe.Pointer(endpoint), unsafe.Pointer(unsafe.SliceData(text)), uint64(len(text)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// URL の host の形（括弧の付いた IPv6、zone の "%25"）が住所の文字なら ip に読む。住所の文字でなければ invalid。
func n_net_host_literal(host unsafe.Pointer, host_bytes uint64, ip unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_net_host_literal
	_f.ints[0] = uintptr(host)
	_f.ints[1] = uintptr(host_bytes)
	_f.ints[2] = uintptr(ip)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(host)
	runtime.KeepAlive(ip)
	return int64(_f.ret)
}

// URL の host の形（括弧の付いた IPv6、zone の "%25"）が住所の文字なら ip に読む。住所の文字でなければ invalid。
func NetHostLiteral(host string, ip *NetIp) (_err error) {
	_r := n_net_host_literal(unsafe.Pointer(unsafe.StringData(host)), uint64(len(host)), unsafe.Pointer(ip))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 二つの住所が同じか（family、住所、IPv6 の zone）。
func n_net_ip_equal(a unsafe.Pointer, b unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_net_ip_equal
	_f.ints[0] = uintptr(a)
	_f.ints[1] = uintptr(b)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(a)
	runtime.KeepAlive(b)
	return int64(_f.ret)
}

// 二つの住所が同じか（family、住所、IPv6 の zone）。
func NetIpEqual(a *NetIp, b *NetIp) (_v0 bool, _err error) {
	_r := n_net_ip_equal(unsafe.Pointer(a), unsafe.Pointer(b))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _r != 0
	return
}

// 全部 0 の住所か（0.0.0.0、::）。
func n_net_ip_is_unspecified(ip unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_net_ip_is_unspecified
	_f.ints[0] = uintptr(ip)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(ip)
	return int64(_f.ret)
}

// 全部 0 の住所か（0.0.0.0、::）。
func NetIpIsUnspecified(ip *NetIp) (_v0 bool, _err error) {
	_r := n_net_ip_is_unspecified(unsafe.Pointer(ip))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _r != 0
	return
}

// loopback か（127.0.0.0/8、::1）。
func n_net_ip_is_loopback(ip unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_net_ip_is_loopback
	_f.ints[0] = uintptr(ip)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(ip)
	return int64(_f.ret)
}

// loopback か（127.0.0.0/8、::1）。
func NetIpIsLoopback(ip *NetIp) (_v0 bool, _err error) {
	_r := n_net_ip_is_loopback(unsafe.Pointer(ip))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _r != 0
	return
}

// multicast か（224.0.0.0/4、ff00::/8）。
func n_net_ip_is_multicast(ip unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_net_ip_is_multicast
	_f.ints[0] = uintptr(ip)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(ip)
	return int64(_f.ret)
}

// multicast か（224.0.0.0/4、ff00::/8）。
func NetIpIsMulticast(ip *NetIp) (_v0 bool, _err error) {
	_r := n_net_ip_is_multicast(unsafe.Pointer(ip))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _r != 0
	return
}

// link-local か（IPv6 の fe80::/10、IPv4 の 169.254.0.0/16：RFC 3927）。
func n_net_ip_is_link_local(ip unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_net_ip_is_link_local
	_f.ints[0] = uintptr(ip)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(ip)
	return int64(_f.ret)
}

// link-local か（IPv6 の fe80::/10、IPv4 の 169.254.0.0/16：RFC 3927）。
func NetIpIsLinkLocal(ip *NetIp) (_v0 bool, _err error) {
	_r := n_net_ip_is_link_local(unsafe.Pointer(ip))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _r != 0
	return
}

// 宛先の住所の並び list を RFC 6724 の 6 の規則 1、2、3、5、6、8、9、10 の順に並べて sorted に容量まで書き、全部の数を
// 返す（規則 4 の home address と規則 7 の native transport は、この系に無い）。宛先ごとの送りの元は net_source が決める。
func n_net_sort_destinations(list unsafe.Pointer, list_count uint64, sorted unsafe.Pointer, sorted_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_net_sort_destinations
	_f.ints[0] = uintptr(list)
	_f.ints[1] = uintptr(list_count)
	_f.ints[2] = uintptr(sorted)
	_f.ints[3] = uintptr(sorted_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(list)
	runtime.KeepAlive(sorted)
	return int64(_f.ret)
}

// 宛先の住所の並び list を RFC 6724 の 6 の規則 1、2、3、5、6、8、9、10 の順に並べて sorted に容量まで書き、全部の数を
// 返す（規則 4 の home address と規則 7 の native transport は、この系に無い）。宛先ごとの送りの元は net_source が決める。
func NetSortDestinations(list []NetIp, sorted []NetIp) (_v0 uint64, _err error) {
	_r := n_net_sort_destinations(unsafe.Pointer(unsafe.SliceData(list)), uint64(len(list)), unsafe.Pointer(unsafe.SliceData(sorted)), uint64(len(sorted)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// adapter の一覧を容量まで書き、全部の数を返す。
func n_net_adapters(adapters unsafe.Pointer, adapters_capacity uint64, adapters_element_bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_net_adapters
	_f.ints[0] = uintptr(adapters)
	_f.ints[1] = uintptr(adapters_capacity)
	_f.ints[2] = uintptr(adapters_element_bytes)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(adapters)
	return int64(_f.ret)
}

// adapter の一覧を容量まで書き、全部の数を返す。
func NetAdapters(adapters []NetAdapter) (_v0 uint64, _err error) {
	for _i := range adapters {
		adapters[_i].Bytes = uint32(unsafe.Sizeof(adapters[_i]))
	}
	_r := n_net_adapters(unsafe.Pointer(unsafe.SliceData(adapters)), uint64(len(adapters)), uint64(unsafe.Sizeof(NetAdapter{})))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// adapter の数。adapter が無ければ not_found。
func n_net_adapter_stats(adapter uint32, stats unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_net_adapter_stats
	_f.ints[0] = uintptr(adapter)
	_f.ints[1] = uintptr(stats)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(stats)
	return int64(_f.ret)
}

// adapter の数。adapter が無ければ not_found。
func NetAdapterStats(adapter uint32, stats *NetStats) (_err error) {
	if stats != nil {
		stats.Bytes = uint32(unsafe.Sizeof(*stats))
	}
	_r := n_net_adapter_stats(adapter, unsafe.Pointer(stats))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 住所の表を容量まで書き、全部の数を返す。
func n_net_addresses(addresses unsafe.Pointer, addresses_capacity uint64, addresses_element_bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_net_addresses
	_f.ints[0] = uintptr(addresses)
	_f.ints[1] = uintptr(addresses_capacity)
	_f.ints[2] = uintptr(addresses_element_bytes)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(addresses)
	return int64(_f.ret)
}

// 住所の表を容量まで書き、全部の数を返す。
func NetAddresses(addresses []NetAddress) (_v0 uint64, _err error) {
	for _i := range addresses {
		addresses[_i].Bytes = uint32(unsafe.Sizeof(addresses[_i]))
	}
	_r := n_net_addresses(unsafe.Pointer(unsafe.SliceData(addresses)), uint64(len(addresses)), uint64(unsafe.Sizeof(NetAddress{})))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 経路の表（RA の既定の router を含む）を容量まで書き、全部の数を返す。
func n_net_routes(routes unsafe.Pointer, routes_capacity uint64, routes_element_bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_net_routes
	_f.ints[0] = uintptr(routes)
	_f.ints[1] = uintptr(routes_capacity)
	_f.ints[2] = uintptr(routes_element_bytes)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(routes)
	return int64(_f.ret)
}

// 経路の表（RA の既定の router を含む）を容量まで書き、全部の数を返す。
func NetRoutes(routes []NetRoute) (_v0 uint64, _err error) {
	for _i := range routes {
		routes[_i].Bytes = uint32(unsafe.Sizeof(routes[_i]))
	}
	_r := n_net_routes(unsafe.Pointer(unsafe.SliceData(routes)), uint64(len(routes)), uint64(unsafe.Sizeof(NetRoute{})))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 近隣の表を容量まで書き、全部の数を返す。
func n_net_neighbors(neighbors unsafe.Pointer, neighbors_capacity uint64, neighbors_element_bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_net_neighbors
	_f.ints[0] = uintptr(neighbors)
	_f.ints[1] = uintptr(neighbors_capacity)
	_f.ints[2] = uintptr(neighbors_element_bytes)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(neighbors)
	return int64(_f.ret)
}

// 近隣の表を容量まで書き、全部の数を返す。
func NetNeighbors(neighbors []NetNeighbor) (_v0 uint64, _err error) {
	for _i := range neighbors {
		neighbors[_i].Bytes = uint32(unsafe.Sizeof(neighbors[_i]))
	}
	_r := n_net_neighbors(unsafe.Pointer(unsafe.SliceData(neighbors)), uint64(len(neighbors)), uint64(unsafe.Sizeof(NetNeighbor{})))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// DNS の server の一覧を容量まで書き、全部の数を返す。
func n_net_dns_servers(servers unsafe.Pointer, servers_capacity uint64, servers_element_bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_net_dns_servers
	_f.ints[0] = uintptr(servers)
	_f.ints[1] = uintptr(servers_capacity)
	_f.ints[2] = uintptr(servers_element_bytes)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(servers)
	return int64(_f.ret)
}

// DNS の server の一覧を容量まで書き、全部の数を返す。
func NetDnsServers(servers []NetDnsServer) (_v0 uint64, _err error) {
	for _i := range servers {
		servers[_i].Bytes = uint32(unsafe.Sizeof(servers[_i]))
	}
	_r := n_net_dns_servers(unsafe.Pointer(unsafe.SliceData(servers)), uint64(len(servers)), uint64(unsafe.Sizeof(NetDnsServer{})))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// adapter、link、住所、経路、DNS の server のどれかが変わると受け取れる見張り。
func n_net_watch(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_net_watch
	_f.ints[0] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// adapter、link、住所、経路、DNS の server のどれかが変わると受け取れる見張り。
func NetWatch() (_v0 Watch, _err error) {
	var _result Watch
	_r := n_net_watch(unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// destination へ送る adapter の id を返し、送りの元の住所を source に書く（RFC 6724 の 5）。経路が無ければ unreachable。
func n_net_source(destination unsafe.Pointer, flags NetSourceFlags, source unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_net_source
	_f.ints[0] = uintptr(destination)
	_f.ints[1] = uintptr(flags)
	_f.ints[2] = uintptr(source)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(destination)
	runtime.KeepAlive(source)
	return int64(_f.ret)
}

// destination へ送る adapter の id を返し、送りの元の住所を source に書く（RFC 6724 の 5）。経路が無ければ unreachable。
func NetSource(destination *NetIp, flags NetSourceFlags, source *NetIp) (_v0 uint32, _err error) {
	_r := n_net_source(unsafe.Pointer(destination), flags, unsafe.Pointer(source))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint32(_r)
	return
}

// adapter が使える状態（link が上がり、IPv4 の住所か link-local でない IPv6 の住所が preferred か deprecated にある）に
// なるまで待つ。loopback のほかに adapter が無ければ network_down。
func n_net_wait_up(until uint64) int64 {
	var _f contractFrame
	_f.fn = _n_net_wait_up
	_f.ints[0] = uintptr(until)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// adapter が使える状態（link が上がり、IPv4 の住所か link-local でない IPv6 の住所が preferred か deprecated にある）に
// なるまで待つ。loopback のほかに adapter が無ければ network_down。
func NetWaitUp(until uint64) (_err error) {
	_r := n_net_wait_up(until)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// target の events のどれかが立つまで待ち、立った出来事を返す（closed はいつも見る）。cancel のどれかが receivable か
// closed になれば cancelled。
func n_net_wait(target Handle, events Event, until uint64, cancel unsafe.Pointer, cancel_count uint64) int64 {
	var _f contractFrame
	_f.fn = _n_net_wait
	_f.ints[0] = uintptr(int64(target))
	_f.ints[1] = uintptr(events)
	_f.ints[2] = uintptr(until)
	_f.ints[3] = uintptr(cancel)
	_f.ints[4] = uintptr(cancel_count)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(cancel)
	return int64(_f.ret)
}

// target の events のどれかが立つまで待ち、立った出来事を返す（closed はいつも見る）。cancel のどれかが receivable か
// closed になれば cancelled。
func NetWait(target Handle, events Event, until uint64, cancel []Handle) (_v0 Event, _err error) {
	_r := n_net_wait(target, events, until, unsafe.Pointer(unsafe.SliceData(cancel)), uint64(len(cancel)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = Event(_r)
	return
}

// socket の local と remote の端。UDP と echo の remote は family が any。echo の local も any。
func n_net_endpoints(socket Handle, local unsafe.Pointer, remote unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_net_endpoints
	_f.ints[0] = uintptr(int64(socket))
	_f.ints[1] = uintptr(local)
	_f.ints[2] = uintptr(remote)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(local)
	runtime.KeepAlive(remote)
	return int64(_f.ret)
}

// socket の local と remote の端。UDP と echo の remote は family が any。echo の local も any。
func NetEndpoints(socket Handle, local *NetEndpoint, remote *NetEndpoint) (_err error) {
	_r := n_net_endpoints(socket, unsafe.Pointer(local), unsafe.Pointer(remote))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// UDP の socket を開く。local の family が any なら両方の family の全部の住所に、住所の bytes が 0 ならその family の
// 全部の住所に立つ。port 0 は空いた port を選ぶ（RFC 6056 の 3.3.1）。
func n_udp_open(local unsafe.Pointer, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_udp_open
	_f.ints[0] = uintptr(local)
	_f.ints[1] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(local)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// UDP の socket を開く。local の family が any なら両方の family の全部の住所に、住所の bytes が 0 ならその family の
// 全部の住所に立つ。port 0 は空いた port を選ぶ（RFC 6056 の 3.3.1）。
func UdpOpen(local *NetEndpoint) (_v0 Udp, _err error) {
	var _result Udp
	_r := n_udp_open(unsafe.Pointer(local), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// socket の組の一つ目を local に開く：組は一つの local に CPU ごとの socket を立て、着いた datagram を一つへ届ける
// （幾つもの CPU で受ける QUIC の server）。cpu はこの socket が受ける CPU（CPU の数は cpu_info の online）。
func n_udp_group_open(local unsafe.Pointer, cpu uint32, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_udp_group_open
	_f.ints[0] = uintptr(local)
	_f.ints[1] = uintptr(cpu)
	_f.ints[2] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(local)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// socket の組の一つ目を local に開く：組は一つの local に CPU ごとの socket を立て、着いた datagram を一つへ届ける
// （幾つもの CPU で受ける QUIC の server）。cpu はこの socket が受ける CPU（CPU の数は cpu_info の online）。
func UdpGroupOpen(local *NetEndpoint, cpu uint32) (_v0 Udp, _err error) {
	var _result Udp
	_r := n_udp_group_open(unsafe.Pointer(local), cpu, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// member の組に、cpu で受ける socket を足す。組の中で cpu が重なれば address_in_use。
func n_udp_group_add(member Udp, cpu uint32, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_udp_group_add
	_f.ints[0] = uintptr(int64(member))
	_f.ints[1] = uintptr(cpu)
	_f.ints[2] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// member の組に、cpu で受ける socket を足す。組の中で cpu が重なれば address_in_use。
func UdpGroupAdd(member Udp, cpu uint32) (_v0 Udp, _err error) {
	var _result Udp
	_r := n_udp_group_add(member, cpu, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// data を一つの datagram として to へ送り、送った byte の数を返す。送りの量が上限なら not_ready。
func n_udp_send(udp Udp, to unsafe.Pointer, data unsafe.Pointer, data_count uint64) int64 {
	var _f contractFrame
	_f.fn = _n_udp_send
	_f.ints[0] = uintptr(int64(udp))
	_f.ints[1] = uintptr(to)
	_f.ints[2] = uintptr(data)
	_f.ints[3] = uintptr(data_count)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(to)
	runtime.KeepAlive(data)
	return int64(_f.ret)
}

// data を一つの datagram として to へ送り、送った byte の数を返す。送りの量が上限なら not_ready。
func UdpSend(udp Udp, to *NetEndpoint, data []uint8) (_v0 uint64, _err error) {
	_r := n_udp_send(udp, unsafe.Pointer(to), unsafe.Pointer(unsafe.SliceData(data)), uint64(len(data)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// UdpSendWait は UdpSend を呼び、進めない間はイベントを w で待って呼び直す。
func UdpSendWait(w Waiter, udp Udp, to *NetEndpoint, data []uint8) (uint64, error) {
	for {
		_v0, _err := UdpSend(udp, to, data)
		if _err != Error(9) {
			return _v0, _err
		}
		if _err := w.Wait(int32(udp), UdpSendable); _err != nil {
			return _v0, _err
		}
	}
}

// 一つ受けて data に容量まで書き、受けた datagram の長さを返す。received に元、宛先、adapter を書く。送った datagram への
// 誤りの知らせは、received を書いてその結果コード（received の result と同じ）で失敗する：data は知らせが含めた元の
// data で、socket はそのまま使える。知らせは偽れ、前に同じ port を使った者への遅れた知らせもありうるので、data で
// 自分が送った datagram かを確かめてから使う。
func n_udp_receive(udp Udp, data unsafe.Pointer, data_capacity uint64, received unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_udp_receive
	_f.ints[0] = uintptr(int64(udp))
	_f.ints[1] = uintptr(data)
	_f.ints[2] = uintptr(data_capacity)
	_f.ints[3] = uintptr(received)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(data)
	runtime.KeepAlive(received)
	return int64(_f.ret)
}

// 一つ受けて data に容量まで書き、受けた datagram の長さを返す。received に元、宛先、adapter を書く。送った datagram への
// 誤りの知らせは、received を書いてその結果コード（received の result と同じ）で失敗する：data は知らせが含めた元の
// data で、socket はそのまま使える。知らせは偽れ、前に同じ port を使った者への遅れた知らせもありうるので、data で
// 自分が送った datagram かを確かめてから使う。
func UdpReceive(udp Udp, data []uint8, received *UdpReceived) (_v0 uint64, _err error) {
	if received != nil {
		received.Bytes = uint32(unsafe.Sizeof(*received))
	}
	_r := n_udp_receive(udp, unsafe.Pointer(unsafe.SliceData(data)), uint64(len(data)), unsafe.Pointer(received))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// UdpReceiveWait は UdpReceive を呼び、進めない間はイベントを w で待って呼び直す。
func UdpReceiveWait(w Waiter, udp Udp, data []uint8, received *UdpReceived) (uint64, error) {
	for {
		_v0, _err := UdpReceive(udp, data, received)
		if _err != Error(9) {
			return _v0, _err
		}
		if _err := w.Wait(int32(udp), UdpReceivable); _err != nil {
			return _v0, _err
		}
	}
}

// udp_receive を until まで待つ。
func n_udp_receive_until(udp Udp, data unsafe.Pointer, data_capacity uint64, received unsafe.Pointer, until uint64, cancel unsafe.Pointer, cancel_count uint64) int64 {
	var _f contractFrame
	var _stack [1]uintptr
	_f.fn = _n_udp_receive_until
	_f.ints[0] = uintptr(int64(udp))
	_f.ints[1] = uintptr(data)
	_f.ints[2] = uintptr(data_capacity)
	_f.ints[3] = uintptr(received)
	_f.ints[4] = uintptr(until)
	_f.ints[5] = uintptr(cancel)
	_stack[0] = uintptr(cancel_count)
	_f.stack = unsafe.Pointer(&_stack[0])
	_f.words = 1
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(data)
	runtime.KeepAlive(received)
	runtime.KeepAlive(cancel)
	return int64(_f.ret)
}

// udp_receive を until まで待つ。
func UdpReceiveUntil(udp Udp, data []uint8, received *UdpReceived, until uint64, cancel []Handle) (_v0 uint64, _err error) {
	if received != nil {
		received.Bytes = uint32(unsafe.Sizeof(*received))
	}
	_r := n_udp_receive_until(udp, unsafe.Pointer(unsafe.SliceData(data)), uint64(len(data)), unsafe.Pointer(received), until, unsafe.Pointer(unsafe.SliceData(cancel)), uint64(len(cancel)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// multicast の群 group に adapter で入る（enter が真）か出る（IPv4 は IGMPv3、IPv6 は MLDv2）。群の family が socket の
// local と違えば invalid。IPv4 の 224.0.0.1 は入らなくても受ける。
func n_udp_join(udp Udp, group unsafe.Pointer, adapter uint32, enter uint8) int64 {
	var _f contractFrame
	_f.fn = _n_udp_join
	_f.ints[0] = uintptr(int64(udp))
	_f.ints[1] = uintptr(group)
	_f.ints[2] = uintptr(adapter)
	_f.ints[3] = uintptr(enter)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(group)
	return int64(_f.ret)
}

// multicast の群 group に adapter で入る（enter が真）か出る（IPv4 は IGMPv3、IPv6 は MLDv2）。群の family が socket の
// local と違えば invalid。IPv4 の 224.0.0.1 は入らなくても受ける。
func UdpJoin(udp Udp, group *NetIp, adapter uint32, enter bool) (_err error) {
	var _b3 uint8
	if enter {
		_b3 = 1
	}
	_r := n_udp_join(udp, unsafe.Pointer(group), adapter, _b3)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// remote へ <SYN> を出して戻る。local が無ければ送りの元の住所と空いた port を核が選ぶ。接続が立つと sendable、
// 立たなければ closed と receivable が立ち、tcp_result がわけを返す。
func n_tcp_connect(remote unsafe.Pointer, local unsafe.Pointer, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_tcp_connect
	_f.ints[0] = uintptr(remote)
	_f.ints[1] = uintptr(local)
	_f.ints[2] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(remote)
	runtime.KeepAlive(local)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// remote へ <SYN> を出して戻る。local が無ければ送りの元の住所と空いた port を核が選ぶ。接続が立つと sendable、
// 立たなければ closed と receivable が立ち、tcp_result がわけを返す。
func TcpConnect(remote *NetEndpoint, local *NetEndpoint) (_v0 Tcp, _err error) {
	var _result Tcp
	_r := n_tcp_connect(unsafe.Pointer(remote), unsafe.Pointer(local), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// remote へつなぎ、立つまで待つ。立たなければ socket を閉じてわけを返す。
func n_tcp_connect_until(remote unsafe.Pointer, local unsafe.Pointer, until uint64, cancel unsafe.Pointer, cancel_count uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_tcp_connect_until
	_f.ints[0] = uintptr(remote)
	_f.ints[1] = uintptr(local)
	_f.ints[2] = uintptr(until)
	_f.ints[3] = uintptr(cancel)
	_f.ints[4] = uintptr(cancel_count)
	_f.ints[5] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(remote)
	runtime.KeepAlive(local)
	runtime.KeepAlive(cancel)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// remote へつなぎ、立つまで待つ。立たなければ socket を閉じてわけを返す。
func TcpConnectUntil(remote *NetEndpoint, local *NetEndpoint, until uint64, cancel []Handle) (_v0 Tcp, _err error) {
	var _result Tcp
	_r := n_tcp_connect_until(unsafe.Pointer(remote), unsafe.Pointer(local), until, unsafe.Pointer(unsafe.SliceData(cancel)), uint64(len(cancel)), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 接続の終わりのわけ。立っているか順に閉じたなら成功、握手の途中なら not_ready（sendable か closed を待つ）、
// 終わっていればわけ（connection_refused、connection_reset、timeout、unreachable、address_in_use ほか）。
func n_tcp_result(tcp Tcp) int64 {
	var _f contractFrame
	_f.fn = _n_tcp_result
	_f.ints[0] = uintptr(int64(tcp))
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 接続の終わりのわけ。立っているか順に閉じたなら成功、握手の途中なら not_ready（sendable か closed を待つ）、
// 終わっていればわけ（connection_refused、connection_reset、timeout、unreachable、address_in_use ほか）。
func TcpResult(tcp Tcp) (_err error) {
	_r := n_tcp_result(tcp)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// local に listener を開く。backlog 0 は既定。local の port が 0 なら核が空いた port（1024〜65535）を選び、net_endpoints
// の local で読める。
func n_tcp_listen(local unsafe.Pointer, backlog uint32, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_tcp_listen
	_f.ints[0] = uintptr(local)
	_f.ints[1] = uintptr(backlog)
	_f.ints[2] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(local)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// local に listener を開く。backlog 0 は既定。local の port が 0 なら核が空いた port（1024〜65535）を選び、net_endpoints
// の local で読める。
func TcpListen(local *NetEndpoint, backlog uint32) (_v0 Tcp, _err error) {
	var _result Tcp
	_r := n_tcp_listen(unsafe.Pointer(local), backlog, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 立った接続を一つ受け、相手の端を remote に書く。
func n_tcp_accept(listener Tcp, remote unsafe.Pointer, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_tcp_accept
	_f.ints[0] = uintptr(int64(listener))
	_f.ints[1] = uintptr(remote)
	_f.ints[2] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(remote)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 立った接続を一つ受け、相手の端を remote に書く。
func TcpAccept(listener Tcp, remote *NetEndpoint) (_v0 Tcp, _err error) {
	var _result Tcp
	_r := n_tcp_accept(listener, unsafe.Pointer(remote), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// TcpAcceptWait は TcpAccept を呼び、進めない間はイベントを w で待って呼び直す。
func TcpAcceptWait(w Waiter, listener Tcp, remote *NetEndpoint) (Tcp, error) {
	for {
		_v0, _err := TcpAccept(listener, remote)
		if _err != Error(9) {
			return _v0, _err
		}
		if _err := w.Wait(int32(listener), TcpReceivable); _err != nil {
			return _v0, _err
		}
	}
}

// tcp_accept を until まで待つ。
func n_tcp_accept_until(listener Tcp, remote unsafe.Pointer, until uint64, cancel unsafe.Pointer, cancel_count uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_tcp_accept_until
	_f.ints[0] = uintptr(int64(listener))
	_f.ints[1] = uintptr(remote)
	_f.ints[2] = uintptr(until)
	_f.ints[3] = uintptr(cancel)
	_f.ints[4] = uintptr(cancel_count)
	_f.ints[5] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(remote)
	runtime.KeepAlive(cancel)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// tcp_accept を until まで待つ。
func TcpAcceptUntil(listener Tcp, remote *NetEndpoint, until uint64, cancel []Handle) (_v0 Tcp, _err error) {
	var _result Tcp
	_r := n_tcp_accept_until(listener, unsafe.Pointer(remote), until, unsafe.Pointer(unsafe.SliceData(cancel)), uint64(len(cancel)), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// data の先頭を送りの輪に入れ、入れた byte の数を返す（相手が受けた印ではない）。輪に空きが無ければ not_ready。
func n_tcp_send(tcp Tcp, data unsafe.Pointer, data_count uint64, flags TcpSendFlags) int64 {
	var _f contractFrame
	_f.fn = _n_tcp_send
	_f.ints[0] = uintptr(int64(tcp))
	_f.ints[1] = uintptr(data)
	_f.ints[2] = uintptr(data_count)
	_f.ints[3] = uintptr(flags)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(data)
	return int64(_f.ret)
}

// data の先頭を送りの輪に入れ、入れた byte の数を返す（相手が受けた印ではない）。輪に空きが無ければ not_ready。
func TcpSend(tcp Tcp, data []uint8, flags TcpSendFlags) (_v0 uint64, _err error) {
	_r := n_tcp_send(tcp, unsafe.Pointer(unsafe.SliceData(data)), uint64(len(data)), flags)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// TcpSendWait は TcpSend を呼び、進めない間はイベントを w で待って呼び直す。
func TcpSendWait(w Waiter, tcp Tcp, data []uint8, flags TcpSendFlags) (uint64, error) {
	for {
		_v0, _err := TcpSend(tcp, data, flags)
		if _err != Error(9) {
			return _v0, _err
		}
		if _err := w.Wait(int32(tcp), TcpSendable); _err != nil {
			return _v0, _err
		}
	}
}

// tcp_send を until まで待つ。
func n_tcp_send_until(tcp Tcp, data unsafe.Pointer, data_count uint64, flags TcpSendFlags, until uint64, cancel unsafe.Pointer, cancel_count uint64) int64 {
	var _f contractFrame
	var _stack [1]uintptr
	_f.fn = _n_tcp_send_until
	_f.ints[0] = uintptr(int64(tcp))
	_f.ints[1] = uintptr(data)
	_f.ints[2] = uintptr(data_count)
	_f.ints[3] = uintptr(flags)
	_f.ints[4] = uintptr(until)
	_f.ints[5] = uintptr(cancel)
	_stack[0] = uintptr(cancel_count)
	_f.stack = unsafe.Pointer(&_stack[0])
	_f.words = 1
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(data)
	runtime.KeepAlive(cancel)
	return int64(_f.ret)
}

// tcp_send を until まで待つ。
func TcpSendUntil(tcp Tcp, data []uint8, flags TcpSendFlags, until uint64, cancel []Handle) (_v0 uint64, _err error) {
	_r := n_tcp_send_until(tcp, unsafe.Pointer(unsafe.SliceData(data)), uint64(len(data)), flags, until, unsafe.Pointer(unsafe.SliceData(cancel)), uint64(len(cancel)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 受けたバイトを data に容量まで写し、写した byte の数を返す。0 は相手が送り終えた（FIN）。
func n_tcp_receive(tcp Tcp, data unsafe.Pointer, data_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_tcp_receive
	_f.ints[0] = uintptr(int64(tcp))
	_f.ints[1] = uintptr(data)
	_f.ints[2] = uintptr(data_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(data)
	return int64(_f.ret)
}

// 受けたバイトを data に容量まで写し、写した byte の数を返す。0 は相手が送り終えた（FIN）。
func TcpReceive(tcp Tcp, data []uint8) (_v0 uint64, _err error) {
	_r := n_tcp_receive(tcp, unsafe.Pointer(unsafe.SliceData(data)), uint64(len(data)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// TcpReceiveWait は TcpReceive を呼び、進めない間はイベントを w で待って呼び直す。
func TcpReceiveWait(w Waiter, tcp Tcp, data []uint8) (uint64, error) {
	for {
		_v0, _err := TcpReceive(tcp, data)
		if _err != Error(9) {
			return _v0, _err
		}
		if _err := w.Wait(int32(tcp), TcpReceivable); _err != nil {
			return _v0, _err
		}
	}
}

// tcp_receive を until まで待つ。
func n_tcp_receive_until(tcp Tcp, data unsafe.Pointer, data_capacity uint64, until uint64, cancel unsafe.Pointer, cancel_count uint64) int64 {
	var _f contractFrame
	_f.fn = _n_tcp_receive_until
	_f.ints[0] = uintptr(int64(tcp))
	_f.ints[1] = uintptr(data)
	_f.ints[2] = uintptr(data_capacity)
	_f.ints[3] = uintptr(until)
	_f.ints[4] = uintptr(cancel)
	_f.ints[5] = uintptr(cancel_count)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(data)
	runtime.KeepAlive(cancel)
	return int64(_f.ret)
}

// tcp_receive を until まで待つ。
func TcpReceiveUntil(tcp Tcp, data []uint8, until uint64, cancel []Handle) (_v0 uint64, _err error) {
	_r := n_tcp_receive_until(tcp, unsafe.Pointer(unsafe.SliceData(data)), uint64(len(data)), until, unsafe.Pointer(unsafe.SliceData(cancel)), uint64(len(cancel)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 送りの輪の後に FIN を送る（RFC 9293 の CLOSE）。受けは相手が終えるまで続く。
func n_tcp_finish(tcp Tcp) int64 {
	var _f contractFrame
	_f.fn = _n_tcp_finish
	_f.ints[0] = uintptr(int64(tcp))
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 送りの輪の後に FIN を送る（RFC 9293 の CLOSE）。受けは相手が終えるまで続く。
func TcpFinish(tcp Tcp) (_err error) {
	_r := n_tcp_finish(tcp)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// RST を送って終える（RFC 9293 の ABORT）。
func n_tcp_abort(tcp Tcp) int64 {
	var _f contractFrame
	_f.fn = _n_tcp_abort
	_f.ints[0] = uintptr(int64(tcp))
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// RST を送って終える（RFC 9293 の ABORT）。
func TcpAbort(tcp Tcp) (_err error) {
	_r := n_tcp_abort(tcp)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 接続の今を status に書く。
func n_tcp_get_status(tcp Tcp, status unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_tcp_get_status
	_f.ints[0] = uintptr(int64(tcp))
	_f.ints[1] = uintptr(status)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(status)
	return int64(_f.ret)
}

// 接続の今を status に書く。
func TcpGetStatus(tcp Tcp, status *TcpStatus) (_err error) {
	if status != nil {
		status.Bytes = uint32(unsafe.Sizeof(*status))
	}
	_r := n_tcp_get_status(tcp, unsafe.Pointer(status))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 選びを set にし（無ければ変えない）、前の選びを was に書く。
func n_tcp_configure(tcp Tcp, set unsafe.Pointer, was unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_tcp_configure
	_f.ints[0] = uintptr(int64(tcp))
	_f.ints[1] = uintptr(set)
	_f.ints[2] = uintptr(was)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(set)
	runtime.KeepAlive(was)
	return int64(_f.ret)
}

// 選びを set にし（無ければ変えない）、前の選びを was に書く。
func TcpConfigure(tcp Tcp, set *TcpOptions, was *TcpOptions) (_err error) {
	if set != nil {
		set.Bytes = uint32(unsafe.Sizeof(*set))
	}
	if was != nil {
		was.Bytes = uint32(unsafe.Sizeof(*was))
	}
	_r := n_tcp_configure(tcp, unsafe.Pointer(set), unsafe.Pointer(was))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// family の echo の socket を開く。
func n_echo_open(family NetFamily, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_echo_open
	_f.ints[0] = uintptr(family)
	_f.ints[1] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// family の echo の socket を開く。
func EchoOpen(family NetFamily) (_v0 Echo, _err error) {
	var _result Echo
	_r := n_echo_open(family, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// peer へ sequence の echo を data を付けて送る。hop_limit 0 は既定。
func n_echo_send(echo Echo, peer unsafe.Pointer, sequence uint16, hop_limit uint8, data unsafe.Pointer, data_count uint64) int64 {
	var _f contractFrame
	_f.fn = _n_echo_send
	_f.ints[0] = uintptr(int64(echo))
	_f.ints[1] = uintptr(peer)
	_f.ints[2] = uintptr(sequence)
	_f.ints[3] = uintptr(hop_limit)
	_f.ints[4] = uintptr(data)
	_f.ints[5] = uintptr(data_count)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(peer)
	runtime.KeepAlive(data)
	return int64(_f.ret)
}

// peer へ sequence の echo を data を付けて送る。hop_limit 0 は既定。
func EchoSend(echo Echo, peer *NetIp, sequence uint16, hop_limit uint8, data []uint8) (_err error) {
	_r := n_echo_send(echo, unsafe.Pointer(peer), sequence, hop_limit, unsafe.Pointer(unsafe.SliceData(data)), uint64(len(data)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// EchoSendWait は EchoSend を呼び、進めない間はイベントを w で待って呼び直す。
func EchoSendWait(w Waiter, echo Echo, peer *NetIp, sequence uint16, hop_limit uint8, data []uint8) (error) {
	for {
		_err := EchoSend(echo, peer, sequence, hop_limit, data)
		if _err != Error(9) {
			return _err
		}
		if _err := w.Wait(int32(echo), EchoSendable); _err != nil {
			return _err
		}
	}
}

// 答えを一つ受けて data に容量まで書き、答えの data の長さを返す。reply に元と sequence と hop_limit を書く。
func n_echo_receive(echo Echo, data unsafe.Pointer, data_capacity uint64, reply unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_echo_receive
	_f.ints[0] = uintptr(int64(echo))
	_f.ints[1] = uintptr(data)
	_f.ints[2] = uintptr(data_capacity)
	_f.ints[3] = uintptr(reply)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(data)
	runtime.KeepAlive(reply)
	return int64(_f.ret)
}

// 答えを一つ受けて data に容量まで書き、答えの data の長さを返す。reply に元と sequence と hop_limit を書く。
func EchoReceive(echo Echo, data []uint8, reply *EchoReply) (_v0 uint64, _err error) {
	if reply != nil {
		reply.Bytes = uint32(unsafe.Sizeof(*reply))
	}
	_r := n_echo_receive(echo, unsafe.Pointer(unsafe.SliceData(data)), uint64(len(data)), unsafe.Pointer(reply))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// EchoReceiveWait は EchoReceive を呼び、進めない間はイベントを w で待って呼び直す。
func EchoReceiveWait(w Waiter, echo Echo, data []uint8, reply *EchoReply) (uint64, error) {
	for {
		_v0, _err := EchoReceive(echo, data, reply)
		if _err != Error(9) {
			return _v0, _err
		}
		if _err := w.Wait(int32(echo), EchoReceivable); _err != nil {
			return _v0, _err
		}
	}
}

// peer へ echo を一つ送って答えを待ち、往復の ns を返す（data は 56 byte、hop_limit 0 は既定）。
func n_net_ping(peer unsafe.Pointer, sequence uint16, hop_limit uint8, until uint64, cancel unsafe.Pointer, cancel_count uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	var _stack [1]uintptr
	_f.fn = _n_net_ping
	_f.ints[0] = uintptr(peer)
	_f.ints[1] = uintptr(sequence)
	_f.ints[2] = uintptr(hop_limit)
	_f.ints[3] = uintptr(until)
	_f.ints[4] = uintptr(cancel)
	_f.ints[5] = uintptr(cancel_count)
	_stack[0] = uintptr(result)
	_f.stack = unsafe.Pointer(&_stack[0])
	_f.words = 1
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(peer)
	runtime.KeepAlive(cancel)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// peer へ echo を一つ送って答えを待ち、往復の ns を返す（data は 56 byte、hop_limit 0 は既定）。
func NetPing(peer *NetIp, sequence uint16, hop_limit uint8, until uint64, cancel []Handle) (_v0 uint64, _err error) {
	var _result uint64
	_r := n_net_ping(unsafe.Pointer(peer), sequence, hop_limit, until, unsafe.Pointer(unsafe.SliceData(cancel)), uint64(len(cancel)), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// TCP の接続か UDP の socket の受けの輪を読むだけに写し、ring に書く。bytes は輪の大きさの求め（0 は今の受けの輪の
// 上限。頁に切り上げ、4 GiB まで）。二度目は同じ輪。socket を閉じると核は写しを取り上げるので、閉じる前に
// net_ring_unmap する。
func n_net_ring_map(socket Handle, bytes uint64, ring unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_net_ring_map
	_f.ints[0] = uintptr(int64(socket))
	_f.ints[1] = uintptr(bytes)
	_f.ints[2] = uintptr(ring)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(ring)
	return int64(_f.ret)
}

// TCP の接続か UDP の socket の受けの輪を読むだけに写し、ring に書く。bytes は輪の大きさの求め（0 は今の受けの輪の
// 上限。頁に切り上げ、4 GiB まで）。二度目は同じ輪。socket を閉じると核は写しを取り上げるので、閉じる前に
// net_ring_unmap する。
func NetRingMap(socket Handle, bytes uint64, ring *NetRing) (_err error) {
	_r := n_net_ring_map(socket, bytes, unsafe.Pointer(ring))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 写しを外す（socket を閉じた後の取り上げの後でもよい）。
func n_net_ring_unmap(ring unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_net_ring_unmap
	_f.ints[0] = uintptr(ring)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(ring)
	return int64(_f.ret)
}

// 写しを外す（socket を閉じた後の取り上げの後でもよい）。
func NetRingUnmap(ring *NetRing) (_err error) {
	_r := n_net_ring_unmap(unsafe.Pointer(ring))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// position まで読んだと核へ返し、position から読める byte の数を返す。読めるものが無ければ not_ready（position は
// 受け取った）。相手が送り終えて全部読んだなら 0。consumed より前か produced より先の位置は invalid。
func n_tcp_ring_consumed(tcp Tcp, position uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_tcp_ring_consumed
	_f.ints[0] = uintptr(int64(tcp))
	_f.ints[1] = uintptr(position)
	_f.ints[2] = uintptr(result)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// position まで読んだと核へ返し、position から読める byte の数を返す。読めるものが無ければ not_ready（position は
// 受け取った）。相手が送り終えて全部読んだなら 0。consumed より前か produced より先の位置は invalid。
func TcpRingConsumed(tcp Tcp, position uint64) (_v0 uint64, _err error) {
	var _result uint64
	_r := n_tcp_ring_consumed(tcp, position, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// TcpRingConsumedWait は TcpRingConsumed を呼び、進めない間はイベントを w で待って呼び直す。
func TcpRingConsumedWait(w Waiter, tcp Tcp, position uint64) (uint64, error) {
	for {
		_v0, _err := TcpRingConsumed(tcp, position)
		if _err != Error(9) {
			return _v0, _err
		}
		if _err := w.Wait(int32(tcp), TcpReceivable); _err != nil {
			return _v0, _err
		}
	}
}

// position（記録の境）まで読んだと核へ返し、position から読める記録の byte の数を返す。読めるものが無ければ
// not_ready（position は受け取った）。
func n_udp_ring_consumed(udp Udp, position uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_udp_ring_consumed
	_f.ints[0] = uintptr(int64(udp))
	_f.ints[1] = uintptr(position)
	_f.ints[2] = uintptr(result)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// position（記録の境）まで読んだと核へ返し、position から読める記録の byte の数を返す。読めるものが無ければ
// not_ready（position は受け取った）。
func UdpRingConsumed(udp Udp, position uint64) (_v0 uint64, _err error) {
	var _result uint64
	_r := n_udp_ring_consumed(udp, position, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// UdpRingConsumedWait は UdpRingConsumed を呼び、進めない間はイベントを w で待って呼び直す。
func UdpRingConsumedWait(w Waiter, udp Udp, position uint64) (uint64, error) {
	for {
		_v0, _err := UdpRingConsumed(udp, position)
		if _err != Error(9) {
			return _v0, _err
		}
		if _err := w.Wait(int32(udp), UdpReceivable); _err != nil {
			return _v0, _err
		}
	}
}

// UDP の写した輪の位置 position（記録の境）の記録を record に書く。
func n_udp_ring_read(ring unsafe.Pointer, position uint64, record unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_udp_ring_read
	_f.ints[0] = uintptr(ring)
	_f.ints[1] = uintptr(position)
	_f.ints[2] = uintptr(record)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(ring)
	runtime.KeepAlive(record)
	return int64(_f.ret)
}

// UDP の写した輪の位置 position（記録の境）の記録を record に書く。
func UdpRingRead(ring *NetRing, position uint64, record *UdpRingRecord) (_err error) {
	if record != nil {
		record.Bytes = uint32(unsafe.Sizeof(*record))
	}
	_r := n_udp_ring_read(unsafe.Pointer(ring), position, unsafe.Pointer(record))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 名前か住所の文字 host へ port でつなぐ（RFC 8305 の Happy Eyeballs）：A と AAAA を並行して問い、AAAA が先に来ればすぐ、
// A が先なら 50 ms だけ AAAA を待ってから、RFC 6724 の順に二つの family を交互に、250 ms ごとに次の宛先を同時に試し、
// 先に立った接続を返す。立たなかった宛先は待たずに次へ進む。info に経過を書く。
func n_net_connect(host unsafe.Pointer, host_bytes uint64, port uint16, until uint64, cancel unsafe.Pointer, cancel_count uint64, info unsafe.Pointer, result unsafe.Pointer) int64 {
	var _f contractFrame
	var _stack [2]uintptr
	_f.fn = _n_net_connect
	_f.ints[0] = uintptr(host)
	_f.ints[1] = uintptr(host_bytes)
	_f.ints[2] = uintptr(port)
	_f.ints[3] = uintptr(until)
	_f.ints[4] = uintptr(cancel)
	_f.ints[5] = uintptr(cancel_count)
	_stack[0] = uintptr(info)
	_stack[1] = uintptr(result)
	_f.stack = unsafe.Pointer(&_stack[0])
	_f.words = 2
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(host)
	runtime.KeepAlive(cancel)
	runtime.KeepAlive(info)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 名前か住所の文字 host へ port でつなぐ（RFC 8305 の Happy Eyeballs）：A と AAAA を並行して問い、AAAA が先に来ればすぐ、
// A が先なら 50 ms だけ AAAA を待ってから、RFC 6724 の順に二つの family を交互に、250 ms ごとに次の宛先を同時に試し、
// 先に立った接続を返す。立たなかった宛先は待たずに次へ進む。info に経過を書く。
func NetConnect(host string, port uint16, until uint64, cancel []Handle, info *NetConnectInfo) (_v0 Tcp, _err error) {
	if info != nil {
		info.Bytes = uint32(unsafe.Sizeof(*info))
	}
	var _result Tcp
	_r := n_net_connect(unsafe.Pointer(unsafe.StringData(host)), uint64(len(host)), port, until, unsafe.Pointer(unsafe.SliceData(cancel)), uint64(len(cancel)), unsafe.Pointer(info), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

func n_packages_answer_head(answer PackagesAnswer, info unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_packages_answer_head
	_f.ints[0] = uintptr(answer)
	_f.ints[1] = uintptr(info)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(info)
	return int64(_f.ret)
}

func PackagesAnswerHead(answer PackagesAnswer, info *PackagesAnswerInfo) (_err error) {
	if info != nil {
		info.Bytes = uint32(unsafe.Sizeof(*info))
	}
	_r := n_packages_answer_head(answer, unsafe.Pointer(info))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

func n_packages_answer_record(answer PackagesAnswer, index uint64, record unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_packages_answer_record
	_f.ints[0] = uintptr(answer)
	_f.ints[1] = uintptr(index)
	_f.ints[2] = uintptr(record)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(record)
	return int64(_f.ret)
}

func PackagesAnswerRecord(answer PackagesAnswer, index uint64, record *PackageRecord) (_err error) {
	if record != nil {
		record.Bytes = uint32(unsafe.Sizeof(*record))
	}
	_r := n_packages_answer_record(answer, index, unsafe.Pointer(record))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

func n_packages_answer_release(answer PackagesAnswer) {
	var _f contractFrame
	_f.fn = _n_packages_answer_release
	_f.ints[0] = uintptr(answer)
	contractCall(unsafe.Pointer(&_f))
}

func PackagesAnswerRelease(answer PackagesAnswer) {
	n_packages_answer_release(answer)
}

// パッケージのファイル（.NPKG を読むために開いたもの）を調べる。答えは package 一つ、entry、permission、installed、
// conflict、problem。宣言を読めなければ答えの result が corrupt で、記録は problem。
func n_packages_inspect(package_ Document, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_packages_inspect
	_f.ints[0] = uintptr(int64(package_))
	_f.ints[1] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// パッケージのファイル（.NPKG を読むために開いたもの）を調べる。答えは package 一つ、entry、permission、installed、
// conflict、problem。宣言を読めなければ答えの result が corrupt で、記録は problem。
func PackagesInspect(package_ Document) (_v0 PackagesAnswer, _err error) {
	var _result PackagesAnswer
	_r := n_packages_inspect(package_, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// マシンと呼ぶ側の利用者の世代のパッケージ（記録は package）。
func n_packages_list(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_packages_list
	_f.ints[0] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// マシンと呼ぶ側の利用者の世代のパッケージ（記録は package）。
func PackagesList() (_v0 PackagesAnswer, _err error) {
	var _result PackagesAnswer
	_r := n_packages_list(unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// マシンと呼ぶ側の利用者の世代の一覧（記録は generation を範囲ごとに新しい順に）。
func n_packages_generations(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_packages_generations
	_f.ints[0] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// マシンと呼ぶ側の利用者の世代の一覧（記録は generation を範囲ごとに新しい順に）。
func PackagesGenerations() (_v0 PackagesAnswer, _err error) {
	var _result PackagesAnswer
	_r := n_packages_generations(unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 今の世代に無いファイルを使っているアプリのうち、呼ぶ側の身元が届くもの（記録は app）。
func n_packages_stale(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_packages_stale
	_f.ints[0] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 今の世代に無いファイルを使っているアプリのうち、呼ぶ側の身元が届くもの（記録は app）。
func PackagesStale() (_v0 PackagesAnswer, _err error) {
	var _result PackagesAnswer
	_r := n_packages_stale(unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// アプリの身元 identity のパッケージのファイルを照合し、合わないものと欠けたものを示す（記録は file）。package（0 個か
// 1 個）を添えれば、同じハッシュのファイルの中身をそこから入れ替える。選択は reset_data だけ。
func n_packages_repair(identity unsafe.Pointer, identity_bytes uint64, scope PackagesScope, options PackagesOptions, package_ unsafe.Pointer, package_count uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	var _stack [1]uintptr
	_f.fn = _n_packages_repair
	_f.ints[0] = uintptr(identity)
	_f.ints[1] = uintptr(identity_bytes)
	_f.ints[2] = uintptr(scope)
	_f.ints[3] = uintptr(options)
	_f.ints[4] = uintptr(package_)
	_f.ints[5] = uintptr(package_count)
	_stack[0] = uintptr(result)
	_f.stack = unsafe.Pointer(&_stack[0])
	_f.words = 1
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(identity)
	runtime.KeepAlive(package_)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// アプリの身元 identity のパッケージのファイルを照合し、合わないものと欠けたものを示す（記録は file）。package（0 個か
// 1 個）を添えれば、同じハッシュのファイルの中身をそこから入れ替える。選択は reset_data だけ。
func PackagesRepair(identity string, scope PackagesScope, options PackagesOptions, package_ []Document) (_v0 PackagesAnswer, _err error) {
	var _result PackagesAnswer
	_r := n_packages_repair(unsafe.Pointer(unsafe.StringData(identity)), uint64(len(identity)), scope, options, unsafe.Pointer(unsafe.SliceData(package_)), uint64(len(package_)), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// アプリの身元 identity のパッケージを消す。選択は keep_data だけ。OS の印のパッケージは消せない（答えが denied）。
func n_packages_remove(identity unsafe.Pointer, identity_bytes uint64, scope PackagesScope, options PackagesOptions, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_packages_remove
	_f.ints[0] = uintptr(identity)
	_f.ints[1] = uintptr(identity_bytes)
	_f.ints[2] = uintptr(scope)
	_f.ints[3] = uintptr(options)
	_f.ints[4] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(identity)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// アプリの身元 identity のパッケージを消す。選択は keep_data だけ。OS の印のパッケージは消せない（答えが denied）。
func PackagesRemove(identity string, scope PackagesScope, options PackagesOptions) (_v0 PackagesAnswer, _err error) {
	var _result PackagesAnswer
	_r := n_packages_remove(unsafe.Pointer(unsafe.StringData(identity)), uint64(len(identity)), scope, options, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// scope の、残した世代の番号 generation へ切り替える。
func n_packages_switch(scope PackagesScope, generation uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_packages_switch
	_f.ints[0] = uintptr(scope)
	_f.ints[1] = uintptr(generation)
	_f.ints[2] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// scope の、残した世代の番号 generation へ切り替える。
func PackagesSwitch(scope PackagesScope, generation uint64) (_v0 PackagesAnswer, _err error) {
	var _result PackagesAnswer
	_r := n_packages_switch(scope, generation, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 導入を始める。答えは progress を何通か、最後に done。選択は menu と desktop。
func n_packages_install(package_ Document, scope PackagesScope, options PackagesOptions, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_packages_install
	_f.ints[0] = uintptr(int64(package_))
	_f.ints[1] = uintptr(scope)
	_f.ints[2] = uintptr(options)
	_f.ints[3] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 導入を始める。答えは progress を何通か、最後に done。選択は menu と desktop。
func PackagesInstall(package_ Document, scope PackagesScope, options PackagesOptions) (_v0 PackagesCall, _err error) {
	var _result PackagesCall
	_r := n_packages_install(package_, scope, options, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 世代の見張りを始める。最初の答えは done、その後は世代が変わるたびに changed。
func n_packages_watch(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_packages_watch
	_f.ints[0] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 世代の見張りを始める。最初の答えは done、その後は世代が変わるたびに changed。
func PackagesWatch() (_v0 PackagesCall, _err error) {
	var _result PackagesCall
	_r := n_packages_watch(unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 答えを待つチャネル。呼び出しが持ち、閉じない。
func n_packages_call_channel(call PackagesCall) Channel {
	var _f contractFrame
	_f.fn = _n_packages_call_channel
	_f.ints[0] = uintptr(call)
	contractRawCall(unsafe.Pointer(&_f))
	return Channel(int32(_f.ret))
}

// 答えを待つチャネル。呼び出しが持ち、閉じない。
func PackagesCallChannel(call PackagesCall) (_v0 Channel) {
	_r := n_packages_call_channel(call)
	_v0 = _r
	return
}

// 来ている答えを一通取る。無ければ not_ready、サービスが閉じれば closed。
func n_packages_call_take(call PackagesCall, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_packages_call_take
	_f.ints[0] = uintptr(call)
	_f.ints[1] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 来ている答えを一通取る。無ければ not_ready、サービスが閉じれば closed。
func PackagesCallTake(call PackagesCall) (_v0 PackagesAnswer, _err error) {
	var _result PackagesAnswer
	_r := n_packages_call_take(call, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 導入の取り消しを送って、すぐに戻る。答えは packages_call_take で取る done で、result は cancelled か、取り消しより先に
// 終わった結果。done を取った後は何もしない。
func n_packages_call_cancel(call PackagesCall) int64 {
	var _f contractFrame
	_f.fn = _n_packages_call_cancel
	_f.ints[0] = uintptr(call)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 導入の取り消しを送って、すぐに戻る。答えは packages_call_take で取る done で、result は cancelled か、取り消しより先に
// 終わった結果。done を取った後は何もしない。
func PackagesCallCancel(call PackagesCall) (_err error) {
	_r := n_packages_call_cancel(call)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

func n_packages_call_close(call PackagesCall) {
	var _f contractFrame
	_f.fn = _n_packages_call_close
	_f.ints[0] = uintptr(call)
	contractCall(unsafe.Pointer(&_f))
}

func PackagesCallClose(call PackagesCall) {
	n_packages_call_close(call)
}

// 段の計測を入れるか。
func n_parallel_profile_enable(enabled uint8) int64 {
	var _f contractFrame
	_f.fn = _n_parallel_profile_enable
	_f.ints[0] = uintptr(enabled)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 段の計測を入れるか。
func ParallelProfileEnable(enabled bool) (_err error) {
	var _b0 uint8
	if enabled {
		_b0 = 1
	}
	_r := n_parallel_profile_enable(_b0)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 段の計測の累積を stats に書く。並列の仕事の中からは not_ready。
func n_parallel_stage_stats(stage ParallelStage, stats unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_parallel_stage_stats
	_f.ints[0] = uintptr(stage)
	_f.ints[1] = uintptr(stats)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(stats)
	return int64(_f.ret)
}

// 段の計測の累積を stats に書く。並列の仕事の中からは not_ready。
func ParallelStageStats(stage ParallelStage, stats *ParallelStats) (_err error) {
	if stats != nil {
		stats.Bytes = uint32(unsafe.Sizeof(*stats))
	}
	_r := n_parallel_stage_stats(stage, unsafe.Pointer(stats))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 段の名前を name にコピーし、全部の byte の数を返す。
func n_parallel_stage_name(stage ParallelStage, name unsafe.Pointer, name_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_parallel_stage_name
	_f.ints[0] = uintptr(stage)
	_f.ints[1] = uintptr(name)
	_f.ints[2] = uintptr(name_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(name)
	return int64(_f.ret)
}

// 段の名前を name にコピーし、全部の byte の数を返す。
func ParallelStageName(stage ParallelStage, name []byte) (_v0 uint64, _err error) {
	_r := n_parallel_stage_name(stage, unsafe.Pointer(unsafe.SliceData(name)), uint64(len(name)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 計測が入っていれば、走っている仕事の段 stage に units の work を足す。
func n_parallel_record_work(stage ParallelStage, units uint64) int64 {
	var _f contractFrame
	_f.fn = _n_parallel_record_work
	_f.ints[0] = uintptr(stage)
	_f.ints[1] = uintptr(units)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 計測が入っていれば、走っている仕事の段 stage に units の work を足す。
func ParallelRecordWork(stage ParallelStage, units uint64) (_err error) {
	_r := n_parallel_record_work(stage, units)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 呼んだスレッドが並列の仕事の中か。
func n_parallel_active() uint8 {
	var _f contractFrame
	_f.fn = _n_parallel_active
	contractRawCall(unsafe.Pointer(&_f))
	return uint8(_f.ret)
}

// 呼んだスレッドが並列の仕事の中か。
func ParallelActive() (_v0 bool) {
	_r := n_parallel_active()
	_v0 = _r != 0
	return
}

// 走っている仕事の受け手の番号：0 は呼ぶ側、1 から N は助け手。
func n_parallel_worker_index() uint32 {
	var _f contractFrame
	_f.fn = _n_parallel_worker_index
	contractRawCall(unsafe.Pointer(&_f))
	return uint32(_f.ret)
}

// 走っている仕事の受け手の番号：0 は呼ぶ側、1 から N は助け手。
func ParallelWorkerIndex() (_v0 uint32) {
	_r := n_parallel_worker_index()
	_v0 = _r
	return
}

// 助け手に配った仕事の数の累積。
func n_parallel_jobs() uint64 {
	var _f contractFrame
	_f.fn = _n_parallel_jobs
	contractRawCall(unsafe.Pointer(&_f))
	return uint64(_f.ret)
}

// 助け手に配った仕事の数の累積。
func ParallelJobs() (_v0 uint64) {
	_r := n_parallel_jobs()
	_v0 = _r
	return
}

// 助け手を使うか（使わなければ呼ぶ側が順に走らせる。同じ仕事を順の道と比べる診断のため）。
func n_parallel_enable(enabled uint8) int64 {
	var _f contractFrame
	_f.fn = _n_parallel_enable
	_f.ints[0] = uintptr(enabled)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 助け手を使うか（使わなければ呼ぶ側が順に走らせる。同じ仕事を順の道と比べる診断のため）。
func ParallelEnable(enabled bool) (_err error) {
	var _b0 uint8
	if enabled {
		_b0 = 1
	}
	_r := n_parallel_enable(_b0)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 助け手のスレッドを止めて片付ける。次の配りで作り直す。
func n_parallel_shutdown() {
	var _f contractFrame
	_f.fn = _n_parallel_shutdown
	contractCall(unsafe.Pointer(&_f))
}

// 助け手のスレッドを止めて片付ける。次の配りで作り直す。
func ParallelShutdown() {
	n_parallel_shutdown()
}

// パスが完全か："C:\…"、"\…"、"/…"。"C:" と "C:a" は "a" と同じく今のフォルダーの中。
func n_path_is_complete(path unsafe.Pointer, path_bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_path_is_complete
	_f.ints[0] = uintptr(path)
	_f.ints[1] = uintptr(path_bytes)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(path)
	return int64(_f.ret)
}

// パスが完全か："C:\…"、"\…"、"/…"。"C:" と "C:a" は "a" と同じく今のフォルダーの中。
func PathIsComplete(path string) (_v0 bool, _err error) {
	_r := n_path_is_complete(unsafe.Pointer(unsafe.StringData(path)), uint64(len(path)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _r != 0
	return
}

// name を folder（完全なパス。そうでなければ根）の中で取り、"." と ".." を解いた "C:\a\b" の形を path にコピーし、全部の
// byte の数を返す。完全な name はそれだけで決まる。
func n_path_join(folder unsafe.Pointer, folder_bytes uint64, name unsafe.Pointer, name_bytes uint64, path unsafe.Pointer, path_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_path_join
	_f.ints[0] = uintptr(folder)
	_f.ints[1] = uintptr(folder_bytes)
	_f.ints[2] = uintptr(name)
	_f.ints[3] = uintptr(name_bytes)
	_f.ints[4] = uintptr(path)
	_f.ints[5] = uintptr(path_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(folder)
	runtime.KeepAlive(name)
	runtime.KeepAlive(path)
	return int64(_f.ret)
}

// name を folder（完全なパス。そうでなければ根）の中で取り、"." と ".." を解いた "C:\a\b" の形を path にコピーし、全部の
// byte の数を返す。完全な name はそれだけで決まる。
func PathJoin(folder string, name string, path []byte) (_v0 uint64, _err error) {
	_r := n_path_join(unsafe.Pointer(unsafe.StringData(folder)), uint64(len(folder)), unsafe.Pointer(unsafe.StringData(name)), uint64(len(name)), unsafe.Pointer(unsafe.SliceData(path)), uint64(len(path)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 利用者が打った名前の完全なパス：今のフォルダーの中の path_join。
func n_path_complete(name unsafe.Pointer, name_bytes uint64, path unsafe.Pointer, path_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_path_complete
	_f.ints[0] = uintptr(name)
	_f.ints[1] = uintptr(name_bytes)
	_f.ints[2] = uintptr(path)
	_f.ints[3] = uintptr(path_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(name)
	runtime.KeepAlive(path)
	return int64(_f.ret)
}

// 利用者が打った名前の完全なパス：今のフォルダーの中の path_join。
func PathComplete(name string, path []byte) (_v0 uint64, _err error) {
	_r := n_path_complete(unsafe.Pointer(unsafe.StringData(name)), uint64(len(name)), unsafe.Pointer(unsafe.SliceData(path)), uint64(len(path)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// パスの最後の名前の始まりの byte の位置（根では path の長さ）。
func n_path_name(path unsafe.Pointer, path_bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_path_name
	_f.ints[0] = uintptr(path)
	_f.ints[1] = uintptr(path_bytes)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(path)
	return int64(_f.ret)
}

// パスの最後の名前の始まりの byte の位置（根では path の長さ）。
func PathName(path string) (_v0 uint64, _err error) {
	_r := n_path_name(unsafe.Pointer(unsafe.StringData(path)), uint64(len(path)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// file: の URL が名指す完全なパス："file:///C:/Users/User/a%20b.html" は C:\Users\User\a b.html、ドライブの無いパス
// （"file:///Users/User"）も C: の上、"file://localhost/" は "file:///"。query と fragment はパスに入らない。url が
// パスの file: の URL でなければ invalid。
func n_path_from_url(url unsafe.Pointer, url_bytes uint64, path unsafe.Pointer, path_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_path_from_url
	_f.ints[0] = uintptr(url)
	_f.ints[1] = uintptr(url_bytes)
	_f.ints[2] = uintptr(path)
	_f.ints[3] = uintptr(path_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(url)
	runtime.KeepAlive(path)
	return int64(_f.ret)
}

// file: の URL が名指す完全なパス："file:///C:/Users/User/a%20b.html" は C:\Users\User\a b.html、ドライブの無いパス
// （"file:///Users/User"）も C: の上、"file://localhost/" は "file:///"。query と fragment はパスに入らない。url が
// パスの file: の URL でなければ invalid。
func PathFromUrl(url string, path []byte) (_v0 uint64, _err error) {
	_r := n_path_from_url(unsafe.Pointer(unsafe.StringData(url)), uint64(len(url)), unsafe.Pointer(unsafe.SliceData(path)), uint64(len(path)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// パスを完全にしてから（path_join）、その file: の URL を url にコピーする。
func n_path_to_url(path unsafe.Pointer, path_bytes uint64, url unsafe.Pointer, url_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_path_to_url
	_f.ints[0] = uintptr(path)
	_f.ints[1] = uintptr(path_bytes)
	_f.ints[2] = uintptr(url)
	_f.ints[3] = uintptr(url_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(path)
	runtime.KeepAlive(url)
	return int64(_f.ret)
}

// パスを完全にしてから（path_join）、その file: の URL を url にコピーする。
func PathToUrl(path string, url []byte) (_v0 uint64, _err error) {
	_r := n_path_to_url(unsafe.Pointer(unsafe.StringData(path)), uint64(len(path)), unsafe.Pointer(unsafe.SliceData(url)), uint64(len(url)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// このアプリの今のフォルダー（完全なパス）。
func n_folder(path unsafe.Pointer, path_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_folder
	_f.ints[0] = uintptr(path)
	_f.ints[1] = uintptr(path_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(path)
	return int64(_f.ret)
}

// このアプリの今のフォルダー（完全なパス）。
func Folder(path []byte) (_v0 uint64, _err error) {
	_r := n_folder(unsafe.Pointer(unsafe.SliceData(path)), uint64(len(path)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 今のフォルダーを変える。フォルダーでなければ not_folder。
func n_folder_set(name unsafe.Pointer, name_bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_folder_set
	_f.ints[0] = uintptr(name)
	_f.ints[1] = uintptr(name_bytes)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(name)
	return int64(_f.ret)
}

// 今のフォルダーを変える。フォルダーでなければ not_folder。
func FolderSet(name string) (_err error) {
	_r := n_folder_set(unsafe.Pointer(unsafe.StringData(name)), uint64(len(name)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// このプロセスの利用者のフォルダー。身元から accounts が引き、一度引けば変わらない。システムの身元には無く "C:\"。
func n_user_folder(path unsafe.Pointer, path_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_user_folder
	_f.ints[0] = uintptr(path)
	_f.ints[1] = uintptr(path_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(path)
	return int64(_f.ret)
}

// このプロセスの利用者のフォルダー。身元から accounts が引き、一度引けば変わらない。システムの身元には無く "C:\"。
func UserFolder(path []byte) (_v0 uint64, _err error) {
	_r := n_user_folder(unsafe.Pointer(unsafe.SliceData(path)), uint64(len(path)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// このプロセスの一時のフォルダー（利用者のフォルダーの AppData\Temp。システムの身元には無く "C:\"）。
func n_temp_folder(path unsafe.Pointer, path_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_temp_folder
	_f.ints[0] = uintptr(path)
	_f.ints[1] = uintptr(path_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(path)
	return int64(_f.ret)
}

// このプロセスの一時のフォルダー（利用者のフォルダーの AppData\Temp。システムの身元には無く "C:\"）。
func TempFolder(path []byte) (_v0 uint64, _err error) {
	_r := n_temp_folder(unsafe.Pointer(unsafe.SliceData(path)), uint64(len(path)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// TLS の検証が信じるルート証明書を置くシステムのフォルダー（中の文書は PEM か DER の証明書）。
func n_certificates_folder(path unsafe.Pointer, path_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_certificates_folder
	_f.ints[0] = uintptr(path)
	_f.ints[1] = uintptr(path_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(path)
	return int64(_f.ret)
}

// TLS の検証が信じるルート証明書を置くシステムのフォルダー（中の文書は PEM か DER の証明書）。
func CertificatesFolder(path []byte) (_v0 uint64, _err error) {
	_r := n_certificates_folder(unsafe.Pointer(unsafe.SliceData(path)), uint64(len(path)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// このアプリのデータのフォルダー <利用者のフォルダー>\AppData\<アプリの身元> を、無ければ作って path にコピーする。アプリの
// 身元を持たない登録されていないプログラムは not_found で、データは親が渡したフォルダーか利用者が選んだ文書に置く。
func n_app_data_folder(path unsafe.Pointer, path_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_app_data_folder
	_f.ints[0] = uintptr(path)
	_f.ints[1] = uintptr(path_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(path)
	return int64(_f.ret)
}

// このアプリのデータのフォルダー <利用者のフォルダー>\AppData\<アプリの身元> を、無ければ作って path にコピーする。アプリの
// 身元を持たない登録されていないプログラムは not_found で、データは親が渡したフォルダーか利用者が選んだ文書に置く。
func AppDataFolder(path []byte) (_v0 uint64, _err error) {
	_r := n_app_data_folder(unsafe.Pointer(unsafe.SliceData(path)), uint64(len(path)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// このアプリが走らせているプログラムの文書の完全なパス。
func n_program_path(path unsafe.Pointer, path_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_program_path
	_f.ints[0] = uintptr(path)
	_f.ints[1] = uintptr(path_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(path)
	return int64(_f.ret)
}

// このアプリが走らせているプログラムの文書の完全なパス。
func ProgramPath(path []byte) (_v0 uint64, _err error) {
	_r := n_program_path(unsafe.Pointer(unsafe.SliceData(path)), uint64(len(path)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 台帳の全部のプログラム（表示名は今の言語）。
func n_programs_list(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_programs_list
	_f.ints[0] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 台帳の全部のプログラム（表示名は今の言語）。
func ProgramsList() (_v0 ProgramList, _err error) {
	var _result ProgramList
	_r := n_programs_list(unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// プログラムの番号（身元の program）の一つの記録（一覧の項 0）。台帳は宣言の文書から同じ番号を作って引き、language の
// 表示名を返す。マシンと呼ぶ側の利用者の世代のどのプログラムでもなければ not_found：登録されていないプログラムか、その
// パッケージが消された。
func n_program_by_number(number uint64, language Language, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_program_by_number
	_f.ints[0] = uintptr(number)
	_f.ints[1] = uintptr(language)
	_f.ints[2] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// プログラムの番号（身元の program）の一つの記録（一覧の項 0）。台帳は宣言の文書から同じ番号を作って引き、language の
// 表示名を返す。マシンと呼ぶ側の利用者の世代のどのプログラムでもなければ not_found：登録されていないプログラムか、その
// パッケージが消された。
func ProgramByNumber(number uint64, language Language) (_v0 ProgramList, _err error) {
	var _result ProgramList
	_r := n_program_by_number(number, language, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

func n_program_list_count(list ProgramList) uint64 {
	var _f contractFrame
	_f.fn = _n_program_list_count
	_f.ints[0] = uintptr(list)
	contractRawCall(unsafe.Pointer(&_f))
	return uint64(_f.ret)
}

func ProgramListCount(list ProgramList) (_v0 uint64) {
	_r := n_program_list_count(list)
	_v0 = _r
	return
}

// 項 index。範囲の外は not_found。
func n_program_list_item(list ProgramList, index uint64, program unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_program_list_item
	_f.ints[0] = uintptr(list)
	_f.ints[1] = uintptr(index)
	_f.ints[2] = uintptr(program)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(program)
	return int64(_f.ret)
}

// 項 index。範囲の外は not_found。
func ProgramListItem(list ProgramList, index uint64, program *Program) (_err error) {
	if program != nil {
		program.Bytes = uint32(unsafe.Sizeof(*program))
	}
	_r := n_program_list_item(list, index, unsafe.Pointer(program))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

func n_program_list_release(list ProgramList) {
	var _f contractFrame
	_f.fn = _n_program_list_release
	_f.ints[0] = uintptr(list)
	contractCall(unsafe.Pointer(&_f))
}

func ProgramListRelease(list ProgramList) {
	n_program_list_release(list)
}

// 一覧の項 index のプログラムをデスクトップのアプリとして起こし、アプリの番号を返す。宣言の引数の後ろに、document が空で
// なければ最後の引数として渡す。capabilities は子に渡す能力（実行できる記憶を新しく作る権利を、シェルとファイルが起こす
// アプリに渡すなど）。
func n_program_run(list ProgramList, index uint64, document unsafe.Pointer, document_bytes uint64, capabilities unsafe.Pointer, capabilities_count uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	var _stack [1]uintptr
	_f.fn = _n_program_run
	_f.ints[0] = uintptr(list)
	_f.ints[1] = uintptr(index)
	_f.ints[2] = uintptr(document)
	_f.ints[3] = uintptr(document_bytes)
	_f.ints[4] = uintptr(capabilities)
	_f.ints[5] = uintptr(capabilities_count)
	_stack[0] = uintptr(result)
	_f.stack = unsafe.Pointer(&_stack[0])
	_f.words = 1
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(document)
	runtime.KeepAlive(capabilities)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 一覧の項 index のプログラムをデスクトップのアプリとして起こし、アプリの番号を返す。宣言の引数の後ろに、document が空で
// なければ最後の引数として渡す。capabilities は子に渡す能力（実行できる記憶を新しく作る権利を、シェルとファイルが起こす
// アプリに渡すなど）。
func ProgramRun(list ProgramList, index uint64, document string, capabilities []Capability) (_v0 uint64, _err error) {
	var _result uint64
	_r := n_program_run(list, index, unsafe.Pointer(unsafe.StringData(document)), uint64(len(document)), unsafe.Pointer(unsafe.SliceData(capabilities)), uint64(len(capabilities)), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 文書を、呼ぶ側の利用者がその種類を開くプログラムで開き、アプリの番号を返す。開くプログラムが無ければ not_found。
func n_program_open_document(path unsafe.Pointer, path_bytes uint64, capabilities unsafe.Pointer, capabilities_count uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_program_open_document
	_f.ints[0] = uintptr(path)
	_f.ints[1] = uintptr(path_bytes)
	_f.ints[2] = uintptr(capabilities)
	_f.ints[3] = uintptr(capabilities_count)
	_f.ints[4] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(path)
	runtime.KeepAlive(capabilities)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 文書を、呼ぶ側の利用者がその種類を開くプログラムで開き、アプリの番号を返す。開くプログラムが無ければ not_found。
func ProgramOpenDocument(path string, capabilities []Capability) (_v0 uint64, _err error) {
	var _result uint64
	_r := n_program_open_document(unsafe.Pointer(unsafe.StringData(path)), uint64(len(path)), unsafe.Pointer(unsafe.SliceData(capabilities)), uint64(len(capabilities)), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 全部の文書の種類の組。
func n_program_claims(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_program_claims
	_f.ints[0] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 全部の文書の種類の組。
func ProgramClaims() (_v0 ProgramClaimList, _err error) {
	var _result ProgramClaimList
	_r := n_program_claims(unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

func n_program_claim_list_count(list ProgramClaimList) uint64 {
	var _f contractFrame
	_f.fn = _n_program_claim_list_count
	_f.ints[0] = uintptr(list)
	contractRawCall(unsafe.Pointer(&_f))
	return uint64(_f.ret)
}

func ProgramClaimListCount(list ProgramClaimList) (_v0 uint64) {
	_r := n_program_claim_list_count(list)
	_v0 = _r
	return
}

func n_program_claim_list_item(list ProgramClaimList, index uint64, claim unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_program_claim_list_item
	_f.ints[0] = uintptr(list)
	_f.ints[1] = uintptr(index)
	_f.ints[2] = uintptr(claim)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(claim)
	return int64(_f.ret)
}

func ProgramClaimListItem(list ProgramClaimList, index uint64, claim *ProgramClaim) (_err error) {
	if claim != nil {
		claim.Bytes = uint32(unsafe.Sizeof(*claim))
	}
	_r := n_program_claim_list_item(list, index, unsafe.Pointer(claim))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

func n_program_claim_list_release(list ProgramClaimList) {
	var _f contractFrame
	_f.fn = _n_program_claim_list_release
	_f.ints[0] = uintptr(list)
	contractCall(unsafe.Pointer(&_f))
}

func ProgramClaimListRelease(list ProgramClaimList) {
	n_program_claim_list_release(list)
}

// マシンの世代と呼ぶ側の利用者の世代のパッケージが宣言するコマンド。name が空なら全部、ほかはその名前のもの（ASCII の
// 大文字と小文字を区別しない。無ければ not_found）。同じ名前が両方の世代にあれば、マシンのものだけ。
func n_program_commands(name unsafe.Pointer, name_bytes uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_program_commands
	_f.ints[0] = uintptr(name)
	_f.ints[1] = uintptr(name_bytes)
	_f.ints[2] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(name)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// マシンの世代と呼ぶ側の利用者の世代のパッケージが宣言するコマンド。name が空なら全部、ほかはその名前のもの（ASCII の
// 大文字と小文字を区別しない。無ければ not_found）。同じ名前が両方の世代にあれば、マシンのものだけ。
func ProgramCommands(name string) (_v0 ProgramCommandList, _err error) {
	var _result ProgramCommandList
	_r := n_program_commands(unsafe.Pointer(unsafe.StringData(name)), uint64(len(name)), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

func n_program_command_list_count(list ProgramCommandList) uint64 {
	var _f contractFrame
	_f.fn = _n_program_command_list_count
	_f.ints[0] = uintptr(list)
	contractRawCall(unsafe.Pointer(&_f))
	return uint64(_f.ret)
}

func ProgramCommandListCount(list ProgramCommandList) (_v0 uint64) {
	_r := n_program_command_list_count(list)
	_v0 = _r
	return
}

func n_program_command_list_item(list ProgramCommandList, index uint64, command unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_program_command_list_item
	_f.ints[0] = uintptr(list)
	_f.ints[1] = uintptr(index)
	_f.ints[2] = uintptr(command)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(command)
	return int64(_f.ret)
}

func ProgramCommandListItem(list ProgramCommandList, index uint64, command *ProgramCommand) (_err error) {
	if command != nil {
		command.Bytes = uint32(unsafe.Sizeof(*command))
	}
	_r := n_program_command_list_item(list, index, unsafe.Pointer(command))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

func n_program_command_list_release(list ProgramCommandList) {
	var _f contractFrame
	_f.fn = _n_program_command_list_release
	_f.ints[0] = uintptr(list)
	contractCall(unsafe.Pointer(&_f))
}

func ProgramCommandListRelease(list ProgramCommandList) {
	n_program_command_list_release(list)
}

// 呼ぶ側の利用者の、台帳の番号 id の起動の入口を出す場所を決める（menu と desktop の和。ほかの旗は invalid）。
func n_program_place(id uint32, flags ProgramFlags) int64 {
	var _f contractFrame
	_f.fn = _n_program_place
	_f.ints[0] = uintptr(id)
	_f.ints[1] = uintptr(flags)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 呼ぶ側の利用者の、台帳の番号 id の起動の入口を出す場所を決める（menu と desktop の和。ほかの旗は invalid）。
func ProgramPlace(id uint32, flags ProgramFlags) (_err error) {
	_r := n_program_place(id, flags)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 呼ぶ側の利用者の、文書の種類 type の既定を台帳の番号 id のプログラムにする。
func n_program_choose(id uint32, type_ unsafe.Pointer, type_bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_program_choose
	_f.ints[0] = uintptr(id)
	_f.ints[1] = uintptr(type_)
	_f.ints[2] = uintptr(type_bytes)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(type_)
	return int64(_f.ret)
}

// 呼ぶ側の利用者の、文書の種類 type の既定を台帳の番号 id のプログラムにする。
func ProgramChoose(id uint32, type_ string) (_err error) {
	_r := n_program_choose(id, unsafe.Pointer(unsafe.StringData(type_)), uint64(len(type_)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// システムの窓で利用者に文書かフォルダーを選ばせる。start は窓の初めの場所（文書の完全なパス、新しい名前、空なら利用者の
// Documents）。呼んだスレッドは窓が閉じるまで待つ。利用者がやめたら cancelled。
func n_document_ask(kind DocumentAskKind, start unsafe.Pointer, start_bytes uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_document_ask
	_f.ints[0] = uintptr(kind)
	_f.ints[1] = uintptr(start)
	_f.ints[2] = uintptr(start_bytes)
	_f.ints[3] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(start)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// システムの窓で利用者に文書かフォルダーを選ばせる。start は窓の初めの場所（文書の完全なパス、新しい名前、空なら利用者の
// Documents）。呼んだスレッドは窓が閉じるまで待つ。利用者がやめたら cancelled。
func DocumentAsk(kind DocumentAskKind, start string) (_v0 DocumentChoice, _err error) {
	var _result DocumentChoice
	_r := n_document_ask(kind, unsafe.Pointer(unsafe.StringData(start)), uint64(len(start)), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 選ばれたパスの数（open_many のほかは 1）。
func n_document_choice_count(choice DocumentChoice) uint64 {
	var _f contractFrame
	_f.fn = _n_document_choice_count
	_f.ints[0] = uintptr(choice)
	contractRawCall(unsafe.Pointer(&_f))
	return uint64(_f.ret)
}

// 選ばれたパスの数（open_many のほかは 1）。
func DocumentChoiceCount(choice DocumentChoice) (_v0 uint64) {
	_r := n_document_choice_count(choice)
	_v0 = _r
	return
}

// index 番目の完全なパスを path に容量まで書き、全部の byte の数を返す。範囲の外は not_found。
func n_document_choice_item(choice DocumentChoice, index uint64, path unsafe.Pointer, path_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_document_choice_item
	_f.ints[0] = uintptr(choice)
	_f.ints[1] = uintptr(index)
	_f.ints[2] = uintptr(path)
	_f.ints[3] = uintptr(path_capacity)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(path)
	return int64(_f.ret)
}

// index 番目の完全なパスを path に容量まで書き、全部の byte の数を返す。範囲の外は not_found。
func DocumentChoiceItem(choice DocumentChoice, index uint64, path []byte) (_v0 uint64, _err error) {
	_r := n_document_choice_item(choice, index, unsafe.Pointer(unsafe.SliceData(path)), uint64(len(path)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

func n_document_choice_release(choice DocumentChoice) {
	var _f contractFrame
	_f.fn = _n_document_choice_release
	_f.ints[0] = uintptr(choice)
	contractCall(unsafe.Pointer(&_f))
}

func DocumentChoiceRelease(choice DocumentChoice) {
	n_document_choice_release(choice)
}

// 依存する者を起こしてよいと管理者に知らせる（管理者が起こしたサービスだけ）。
func n_service_ready() int64 {
	var _f contractFrame
	_f.fn = _n_service_ready
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 依存する者を起こしてよいと管理者に知らせる（管理者が起こしたサービスだけ）。
func ServiceReady() (_err error) {
	_r := n_service_ready()
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// セッションの始めか終わりを管理者に知らせる。受けるのは宣言のケイパビリティに identity_grant を持つサービスからだけ。
func n_service_session(kind ServiceSessionKind, user uint32, session uint32) int64 {
	var _f contractFrame
	_f.fn = _n_service_session
	_f.ints[0] = uintptr(kind)
	_f.ints[1] = uintptr(user)
	_f.ints[2] = uintptr(session)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// セッションの始めか終わりを管理者に知らせる。受けるのは宣言のケイパビリティに identity_grant を持つサービスからだけ。
func ServiceSession(kind ServiceSessionKind, user uint32, session uint32) (_err error) {
	_r := n_service_session(kind, user, session)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 全部のサービスの実例（設定の窓の「サービス」の頁）。
func n_services_list(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_services_list
	_f.ints[0] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 全部のサービスの実例（設定の窓の「サービス」の頁）。
func ServicesList() (_v0 ServiceList, _err error) {
	var _result ServiceList
	_r := n_services_list(unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

func n_service_list_count(list ServiceList) uint64 {
	var _f contractFrame
	_f.fn = _n_service_list_count
	_f.ints[0] = uintptr(list)
	contractRawCall(unsafe.Pointer(&_f))
	return uint64(_f.ret)
}

func ServiceListCount(list ServiceList) (_v0 uint64) {
	_r := n_service_list_count(list)
	_v0 = _r
	return
}

func n_service_list_item(list ServiceList, index uint64, status unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_service_list_item
	_f.ints[0] = uintptr(list)
	_f.ints[1] = uintptr(index)
	_f.ints[2] = uintptr(status)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(status)
	return int64(_f.ret)
}

func ServiceListItem(list ServiceList, index uint64, status *ServiceStatus) (_err error) {
	if status != nil {
		status.Bytes = uint32(unsafe.Sizeof(*status))
	}
	_r := n_service_list_item(list, index, unsafe.Pointer(status))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 項 index の実例で最後に終わったアプリの終わり方。まだ終わっていなければ kind が 0。
func n_service_list_end(list ServiceList, index uint64, end unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_service_list_end
	_f.ints[0] = uintptr(list)
	_f.ints[1] = uintptr(index)
	_f.ints[2] = uintptr(end)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(end)
	return int64(_f.ret)
}

// 項 index の実例で最後に終わったアプリの終わり方。まだ終わっていなければ kind が 0。
func ServiceListEnd(list ServiceList, index uint64, end *AppEnd) (_err error) {
	if end != nil {
		end.Bytes = uint32(unsafe.Sizeof(*end))
	}
	_r := n_service_list_end(list, index, unsafe.Pointer(end))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

func n_service_list_release(list ServiceList) {
	var _f contractFrame
	_f.fn = _n_service_list_release
	_f.ints[0] = uintptr(list)
	contractCall(unsafe.Pointer(&_f))
}

func ServiceListRelease(list ServiceList) {
	n_service_list_release(list)
}

// name と argument の実例を起こし直すか止める。
func n_services_control(op ServiceControl, name unsafe.Pointer, name_bytes uint64, argument unsafe.Pointer, argument_bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_services_control
	_f.ints[0] = uintptr(op)
	_f.ints[1] = uintptr(name)
	_f.ints[2] = uintptr(name_bytes)
	_f.ints[3] = uintptr(argument)
	_f.ints[4] = uintptr(argument_bytes)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(name)
	runtime.KeepAlive(argument)
	return int64(_f.ret)
}

// name と argument の実例を起こし直すか止める。
func ServicesControl(op ServiceControl, name string, argument string) (_err error) {
	_r := n_services_control(op, unsafe.Pointer(unsafe.StringData(name)), uint64(len(name)), unsafe.Pointer(unsafe.StringData(argument)), uint64(len(argument)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 呼ぶ側のセッションを終え、ログインの窓へ戻る。
func n_session_end() int64 {
	var _f contractFrame
	_f.fn = _n_session_end
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 呼ぶ側のセッションを終え、ログインの窓へ戻る。
func SessionEnd() (_err error) {
	_r := n_session_end()
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 機械を止めるか起動し直す（power_off か reboot）。戻るのは失敗の時だけ。
func n_machine_power(op MachinePowerOp) int64 {
	var _f contractFrame
	_f.fn = _n_machine_power
	_f.ints[0] = uintptr(op)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 機械を止めるか起動し直す（power_off か reboot）。戻るのは失敗の時だけ。
func MachinePower(op MachinePowerOp) (_err error) {
	_r := n_machine_power(op)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 利用者が選んだ電源の変更：アプリは窓を残して取りやめられ、すぐ戻る。進み方はシェルが電源の状態で読む。
func n_machine_choose(op MachinePowerOp) int64 {
	var _f contractFrame
	_f.fn = _n_machine_choose
	_f.ints[0] = uintptr(op)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 利用者が選んだ電源の変更：アプリは窓を残して取りやめられ、すぐ戻る。進み方はシェルが電源の状態で読む。
func MachineChoose(op MachinePowerOp) (_err error) {
	_r := n_machine_choose(op)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 画面 screen（画面の一覧の id。0 は主画面）の絵。
func n_machine_screen(screen uint32, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_machine_screen
	_f.ints[0] = uintptr(screen)
	_f.ints[1] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 画面 screen（画面の一覧の id。0 は主画面）の絵。
func MachineScreen(screen uint32) (_v0 ScreenPicture, _err error) {
	var _result ScreenPicture
	_r := n_machine_screen(screen, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

func n_screen_picture_size(picture ScreenPicture, size unsafe.Pointer) {
	var _f contractFrame
	_f.fn = _n_screen_picture_size
	_f.ints[0] = uintptr(picture)
	_f.ints[1] = uintptr(size)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(size)
}

func ScreenPictureSize(picture ScreenPicture, size *ScreenSize) {
	n_screen_picture_size(picture, unsafe.Pointer(size))
}

// 画素を pixels に容量まで写し、全部の画素の数（width × height）を返す。
func n_screen_picture_pixels(picture ScreenPicture, pixels unsafe.Pointer, pixels_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_screen_picture_pixels
	_f.ints[0] = uintptr(picture)
	_f.ints[1] = uintptr(pixels)
	_f.ints[2] = uintptr(pixels_capacity)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(pixels)
	return int64(_f.ret)
}

// 画素を pixels に容量まで写し、全部の画素の数（width × height）を返す。
func ScreenPicturePixels(picture ScreenPicture, pixels []uint32) (_v0 uint64, _err error) {
	_r := n_screen_picture_pixels(picture, unsafe.Pointer(unsafe.SliceData(pixels)), uint64(len(pixels)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

func n_screen_picture_release(picture ScreenPicture) {
	var _f contractFrame
	_f.fn = _n_screen_picture_release
	_f.ints[0] = uintptr(picture)
	contractCall(unsafe.Pointer(&_f))
}

func ScreenPictureRelease(picture ScreenPicture) {
	n_screen_picture_release(picture)
}

// 装置を指す番号（同じ文字は同じ番号。モニターの識別子など）。0 にはならない。
func n_setting_device(text unsafe.Pointer, text_bytes uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_setting_device
	_f.ints[0] = uintptr(text)
	_f.ints[1] = uintptr(text_bytes)
	_f.ints[2] = uintptr(result)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(text)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 装置を指す番号（同じ文字は同じ番号。モニターの識別子など）。0 にはならない。
func SettingDevice(text string) (_v0 uint64, _err error) {
	var _result uint64
	_r := n_setting_device(unsafe.Pointer(unsafe.StringData(text)), uint64(len(text)), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 値を value に容量まで書き、値の全部の byte の数を返す。保存された値が無ければ今の値か既定。
func n_setting_get(id unsafe.Pointer, value unsafe.Pointer, value_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_setting_get
	_f.ints[0] = uintptr(id)
	_f.ints[1] = uintptr(value)
	_f.ints[2] = uintptr(value_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(id)
	runtime.KeepAlive(value)
	return int64(_f.ret)
}

// 値を value に容量まで書き、値の全部の byte の数を返す。保存された値が無ければ今の値か既定。
func SettingGet(id *SettingId, value []uint8) (_v0 uint64, _err error) {
	_r := n_setting_get(unsafe.Pointer(id), unsafe.Pointer(unsafe.SliceData(value)), uint64(len(value)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// i32 の値（bool、int、enum）。値の長さが 4 でなければ protocol。
func n_setting_get_int(id unsafe.Pointer, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_setting_get_int
	_f.ints[0] = uintptr(id)
	_f.ints[1] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(id)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// i32 の値（bool、int、enum）。値の長さが 4 でなければ protocol。
func SettingGetInt(id *SettingId) (_v0 int32, _err error) {
	var _result int32
	_r := n_setting_get_int(unsafe.Pointer(id), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 値を確かめ、適用し、保存し、見張りへ知らせる。失敗すれば前の値へ戻し、reason に理由を書く（成功は ok）。
func n_setting_set(id unsafe.Pointer, value unsafe.Pointer, value_count uint64, reason unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_setting_set
	_f.ints[0] = uintptr(id)
	_f.ints[1] = uintptr(value)
	_f.ints[2] = uintptr(value_count)
	_f.ints[3] = uintptr(reason)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(id)
	runtime.KeepAlive(value)
	runtime.KeepAlive(reason)
	return int64(_f.ret)
}

// 値を確かめ、適用し、保存し、見張りへ知らせる。失敗すれば前の値へ戻し、reason に理由を書く（成功は ok）。
func SettingSet(id *SettingId, value []uint8) (_v0 SettingReason, _err error) {
	var _o3 SettingReason
	_r := n_setting_set(unsafe.Pointer(id), unsafe.Pointer(unsafe.SliceData(value)), uint64(len(value)), unsafe.Pointer(&_o3))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _o3
	return
}

func n_setting_set_int(id unsafe.Pointer, value int32, reason unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_setting_set_int
	_f.ints[0] = uintptr(id)
	_f.ints[1] = uintptr(int64(value))
	_f.ints[2] = uintptr(reason)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(id)
	runtime.KeepAlive(reason)
	return int64(_f.ret)
}

func SettingSetInt(id *SettingId, value int32) (_v0 SettingReason, _err error) {
	var _o2 SettingReason
	_r := n_setting_set_int(unsafe.Pointer(id), value, unsafe.Pointer(&_o2))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _o2
	return
}

// 今の値が expected のときだけ書く（読んで直す者がほかの変更を消さない）。違えば busy で、reason は not_the_same。
func n_setting_set_if(id unsafe.Pointer, expected unsafe.Pointer, expected_count uint64, value unsafe.Pointer, value_count uint64, reason unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_setting_set_if
	_f.ints[0] = uintptr(id)
	_f.ints[1] = uintptr(expected)
	_f.ints[2] = uintptr(expected_count)
	_f.ints[3] = uintptr(value)
	_f.ints[4] = uintptr(value_count)
	_f.ints[5] = uintptr(reason)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(id)
	runtime.KeepAlive(expected)
	runtime.KeepAlive(value)
	runtime.KeepAlive(reason)
	return int64(_f.ret)
}

// 今の値が expected のときだけ書く（読んで直す者がほかの変更を消さない）。違えば busy で、reason は not_the_same。
func SettingSetIf(id *SettingId, expected []uint8, value []uint8) (_v0 SettingReason, _err error) {
	var _o5 SettingReason
	_r := n_setting_set_if(unsafe.Pointer(id), unsafe.Pointer(unsafe.SliceData(expected)), uint64(len(expected)), unsafe.Pointer(unsafe.SliceData(value)), uint64(len(value)), unsafe.Pointer(&_o5))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _o5
	return
}

// 期限つきの試し：trial_ms の間に setting_commit が来なければ settings が前の値へ戻す。revert_to は保存された値が無い時に
// 戻す先（空なら無い）。
func n_setting_try(id unsafe.Pointer, value unsafe.Pointer, value_count uint64, revert_to unsafe.Pointer, revert_to_count uint64, trial_ms uint32, reason unsafe.Pointer) int64 {
	var _f contractFrame
	var _stack [1]uintptr
	_f.fn = _n_setting_try
	_f.ints[0] = uintptr(id)
	_f.ints[1] = uintptr(value)
	_f.ints[2] = uintptr(value_count)
	_f.ints[3] = uintptr(revert_to)
	_f.ints[4] = uintptr(revert_to_count)
	_f.ints[5] = uintptr(trial_ms)
	_stack[0] = uintptr(reason)
	_f.stack = unsafe.Pointer(&_stack[0])
	_f.words = 1
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(id)
	runtime.KeepAlive(value)
	runtime.KeepAlive(revert_to)
	runtime.KeepAlive(reason)
	return int64(_f.ret)
}

// 期限つきの試し：trial_ms の間に setting_commit が来なければ settings が前の値へ戻す。revert_to は保存された値が無い時に
// 戻す先（空なら無い）。
func SettingTry(id *SettingId, value []uint8, revert_to []uint8, trial_ms uint32) (_v0 SettingReason, _err error) {
	var _o6 SettingReason
	_r := n_setting_try(unsafe.Pointer(id), unsafe.Pointer(unsafe.SliceData(value)), uint64(len(value)), unsafe.Pointer(unsafe.SliceData(revert_to)), uint64(len(revert_to)), trial_ms, unsafe.Pointer(&_o6))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _o6
	return
}

// 見せるだけの適用（引いている途中の滑り棒など）。保存しない。setting_commit で今の値を保存し、setting_revert かこの
// プロセスの接続が閉じると前の値へ戻る。続けて呼んでよく、戻す先は最初の前の値。試しの要る鍵は断る（needs_trial）。
func n_setting_preview(id unsafe.Pointer, value unsafe.Pointer, value_count uint64, reason unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_setting_preview
	_f.ints[0] = uintptr(id)
	_f.ints[1] = uintptr(value)
	_f.ints[2] = uintptr(value_count)
	_f.ints[3] = uintptr(reason)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(id)
	runtime.KeepAlive(value)
	runtime.KeepAlive(reason)
	return int64(_f.ret)
}

// 見せるだけの適用（引いている途中の滑り棒など）。保存しない。setting_commit で今の値を保存し、setting_revert かこの
// プロセスの接続が閉じると前の値へ戻る。続けて呼んでよく、戻す先は最初の前の値。試しの要る鍵は断る（needs_trial）。
func SettingPreview(id *SettingId, value []uint8) (_v0 SettingReason, _err error) {
	var _o3 SettingReason
	_r := n_setting_preview(unsafe.Pointer(id), unsafe.Pointer(unsafe.SliceData(value)), uint64(len(value)), unsafe.Pointer(&_o3))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _o3
	return
}

// 試しか見せるだけの値を保存して確定する。
func n_setting_commit(id unsafe.Pointer, reason unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_setting_commit
	_f.ints[0] = uintptr(id)
	_f.ints[1] = uintptr(reason)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(id)
	runtime.KeepAlive(reason)
	return int64(_f.ret)
}

// 試しか見せるだけの値を保存して確定する。
func SettingCommit(id *SettingId) (_v0 SettingReason, _err error) {
	var _o1 SettingReason
	_r := n_setting_commit(unsafe.Pointer(id), unsafe.Pointer(&_o1))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _o1
	return
}

// 試しか見せるだけの値をやめ、前の値へ戻す。
func n_setting_revert(id unsafe.Pointer, reason unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_setting_revert
	_f.ints[0] = uintptr(id)
	_f.ints[1] = uintptr(reason)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(id)
	runtime.KeepAlive(reason)
	return int64(_f.ret)
}

// 試しか見せるだけの値をやめ、前の値へ戻す。
func SettingRevert(id *SettingId) (_v0 SettingReason, _err error) {
	var _o1 SettingReason
	_r := n_setting_revert(unsafe.Pointer(id), unsafe.Pointer(&_o1))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _o1
	return
}

// 見張りを開く。domain か key に setting_any。
func n_setting_watch_open(domain uint32, key uint32, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_setting_watch_open
	_f.ints[0] = uintptr(domain)
	_f.ints[1] = uintptr(key)
	_f.ints[2] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 見張りを開く。domain か key に setting_any。
func SettingWatchOpen(domain uint32, key uint32) (_v0 SettingWatch, _err error) {
	var _result SettingWatch
	_r := n_setting_watch_open(domain, key, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 見張りの知らせが届くチャネル（receivable で待つ）。見張りが持ち、閉じない。
func n_setting_watch_channel(watch SettingWatch) Channel {
	var _f contractFrame
	_f.fn = _n_setting_watch_channel
	_f.ints[0] = uintptr(watch)
	contractRawCall(unsafe.Pointer(&_f))
	return Channel(int32(_f.ret))
}

// 見張りの知らせが届くチャネル（receivable で待つ）。見張りが持ち、閉じない。
func SettingWatchChannel(watch SettingWatch) (_v0 Channel) {
	_r := n_setting_watch_channel(watch)
	_v0 = _r
	return
}

// この見張りへの知らせの数。settings は知らせを送る前に増やすので、待たずに変わったかを知りたい読み手は、前に見た数と
// 比べる（カーネルに入らない）。
func n_setting_watch_changes(watch SettingWatch) uint64 {
	var _f contractFrame
	_f.fn = _n_setting_watch_changes
	_f.ints[0] = uintptr(watch)
	contractRawCall(unsafe.Pointer(&_f))
	return uint64(_f.ret)
}

// この見張りへの知らせの数。settings は知らせを送る前に増やすので、待たずに変わったかを知りたい読み手は、前に見た数と
// 比べる（カーネルに入らない）。
func SettingWatchChanges(watch SettingWatch) (_v0 uint64) {
	_r := n_setting_watch_changes(watch)
	_v0 = _r
	return
}

// 届いた一通を取る。無ければ not_ready。
func n_setting_watch_take(watch SettingWatch, change unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_setting_watch_take
	_f.ints[0] = uintptr(watch)
	_f.ints[1] = uintptr(change)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(change)
	return int64(_f.ret)
}

// 届いた一通を取る。無ければ not_ready。
func SettingWatchTake(watch SettingWatch, change *SettingChanged) (_err error) {
	if change != nil {
		change.Bytes = uint32(unsafe.Sizeof(*change))
	}
	_r := n_setting_watch_take(watch, unsafe.Pointer(change))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 見張りを閉じる。
func n_setting_watch_close(watch SettingWatch) {
	var _f contractFrame
	_f.fn = _n_setting_watch_close
	_f.ints[0] = uintptr(watch)
	contractCall(unsafe.Pointer(&_f))
}

// 見張りを閉じる。
func SettingWatchClose(watch SettingWatch) {
	n_setting_watch_close(watch)
}

// 見える宣言を declarations に容量まで書き、全部の数を返す。
func n_setting_list(declarations unsafe.Pointer, declarations_capacity uint64, declarations_element_bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_setting_list
	_f.ints[0] = uintptr(declarations)
	_f.ints[1] = uintptr(declarations_capacity)
	_f.ints[2] = uintptr(declarations_element_bytes)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(declarations)
	return int64(_f.ret)
}

// 見える宣言を declarations に容量まで書き、全部の数を返す。
func SettingList(declarations []SettingDecl) (_v0 uint64, _err error) {
	for _i := range declarations {
		declarations[_i].Bytes = uint32(unsafe.Sizeof(declarations[_i]))
	}
	_r := n_setting_list(unsafe.Pointer(unsafe.SliceData(declarations)), uint64(len(declarations)), uint64(unsafe.Sizeof(SettingDecl{})))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// プログラムの鍵の宣言（プログラムの始めに一度。同じ宣言を繰り返してよい）。型か範囲を変えると、合わない値は捨てられる。
func n_setting_declare(declarations unsafe.Pointer, declarations_count uint64, declarations_element_bytes uint64, reason unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_setting_declare
	_f.ints[0] = uintptr(declarations)
	_f.ints[1] = uintptr(declarations_count)
	_f.ints[2] = uintptr(declarations_element_bytes)
	_f.ints[3] = uintptr(reason)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(declarations)
	runtime.KeepAlive(reason)
	return int64(_f.ret)
}

// プログラムの鍵の宣言（プログラムの始めに一度。同じ宣言を繰り返してよい）。型か範囲を変えると、合わない値は捨てられる。
func SettingDeclare(declarations []SettingDecl) (_v0 SettingReason, _err error) {
	for _i := range declarations {
		declarations[_i].Bytes = uint32(unsafe.Sizeof(declarations[_i]))
	}
	var _o3 SettingReason
	_r := n_setting_declare(unsafe.Pointer(unsafe.SliceData(declarations)), uint64(len(declarations)), uint64(unsafe.Sizeof(SettingDecl{})), unsafe.Pointer(&_o3))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _o3
	return
}

// 領域の持ち主（システムのサービス）になる：専用の接続を開いて領域の鍵の宣言を送り、settings が宣言の全部を受け入れるまで
// until まで待って、そのチャネルを返す。戻った後は、ほかのプログラムがその鍵を読み書きできる（依存する者を起動してよいと
// 知らせる service_ready はこの後に呼ぶ）。宣言は順に入り、断られた宣言があればその結果コードで失敗して接続を閉じる。
// 接続を閉じれば持ち主でなくなる。適用の依頼は setting_owner_take で取る。
func n_setting_owner_open(declarations unsafe.Pointer, declarations_count uint64, declarations_element_bytes uint64, until uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_setting_owner_open
	_f.ints[0] = uintptr(declarations)
	_f.ints[1] = uintptr(declarations_count)
	_f.ints[2] = uintptr(declarations_element_bytes)
	_f.ints[3] = uintptr(until)
	_f.ints[4] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(declarations)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 領域の持ち主（システムのサービス）になる：専用の接続を開いて領域の鍵の宣言を送り、settings が宣言の全部を受け入れるまで
// until まで待って、そのチャネルを返す。戻った後は、ほかのプログラムがその鍵を読み書きできる（依存する者を起動してよいと
// 知らせる service_ready はこの後に呼ぶ）。宣言は順に入り、断られた宣言があればその結果コードで失敗して接続を閉じる。
// 接続を閉じれば持ち主でなくなる。適用の依頼は setting_owner_take で取る。
func SettingOwnerOpen(declarations []SettingDecl, until uint64) (_v0 Channel, _err error) {
	for _i := range declarations {
		declarations[_i].Bytes = uint32(unsafe.Sizeof(declarations[_i]))
	}
	var _result Channel
	_r := n_setting_owner_open(unsafe.Pointer(unsafe.SliceData(declarations)), uint64(len(declarations)), uint64(unsafe.Sizeof(SettingDecl{})), until, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 機械の事実が変わって鍵の範囲や選べる値やこの機械で効くかが変わった時、同じ接続から宣言し直す。答えは待たず、
// setting_owner_take が受ける。
func n_setting_owner_declare(owner Channel, declarations unsafe.Pointer, declarations_count uint64, declarations_element_bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_setting_owner_declare
	_f.ints[0] = uintptr(int64(owner))
	_f.ints[1] = uintptr(declarations)
	_f.ints[2] = uintptr(declarations_count)
	_f.ints[3] = uintptr(declarations_element_bytes)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(declarations)
	return int64(_f.ret)
}

// 機械の事実が変わって鍵の範囲や選べる値やこの機械で効くかが変わった時、同じ接続から宣言し直す。答えは待たず、
// setting_owner_take が受ける。
func SettingOwnerDeclare(owner Channel, declarations []SettingDecl) (_err error) {
	for _i := range declarations {
		declarations[_i].Bytes = uint32(unsafe.Sizeof(declarations[_i]))
	}
	_r := n_setting_owner_declare(owner, unsafe.Pointer(unsafe.SliceData(declarations)), uint64(len(declarations)), uint64(unsafe.Sizeof(SettingDecl{})))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 適用の依頼を一つ取る：request と、値を value に書き、値の byte の数を返す。値が容量より長ければ取らずに長さだけを返す。
// 断られた宣言の答えが先に届いていれば、その結果コードで失敗する。依頼が無ければ not_ready。
func n_setting_owner_take(owner Channel, request unsafe.Pointer, value unsafe.Pointer, value_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_setting_owner_take
	_f.ints[0] = uintptr(int64(owner))
	_f.ints[1] = uintptr(request)
	_f.ints[2] = uintptr(value)
	_f.ints[3] = uintptr(value_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(request)
	runtime.KeepAlive(value)
	return int64(_f.ret)
}

// 適用の依頼を一つ取る：request と、値を value に書き、値の byte の数を返す。値が容量より長ければ取らずに長さだけを返す。
// 断られた宣言の答えが先に届いていれば、その結果コードで失敗する。依頼が無ければ not_ready。
func SettingOwnerTake(owner Channel, request *SettingOwnerRequest, value []uint8) (_v0 uint64, _err error) {
	if request != nil {
		request.Bytes = uint32(unsafe.Sizeof(*request))
	}
	_r := n_setting_owner_take(owner, unsafe.Pointer(request), unsafe.Pointer(unsafe.SliceData(value)), uint64(len(value)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// SettingOwnerTakeWait は SettingOwnerTake を呼び、進めない間はイベントを w で待って呼び直す。
func SettingOwnerTakeWait(w Waiter, owner Channel, request *SettingOwnerRequest, value []uint8) (uint64, error) {
	for {
		_v0, _err := SettingOwnerTake(owner, request, value)
		if _err != Error(9) {
			return _v0, _err
		}
		if _err := w.Wait(int32(owner), ChannelReceivable); _err != nil {
			return _v0, _err
		}
	}
}

// 依頼 serial への答え：result は 0 か負の結果コード。
func n_setting_owner_answer(owner Channel, serial uint32, result int64) int64 {
	var _f contractFrame
	_f.fn = _n_setting_owner_answer
	_f.ints[0] = uintptr(int64(owner))
	_f.ints[1] = uintptr(serial)
	_f.ints[2] = uintptr(int64(result))
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 依頼 serial への答え：result は 0 か負の結果コード。
func SettingOwnerAnswer(owner Channel, serial uint32, result int64) (_err error) {
	_r := n_setting_owner_answer(owner, serial, result)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 前面の利用者が変わった（セッションのサービスだけが呼べる）。
func n_setting_session(user uint32) int64 {
	var _f contractFrame
	_f.fn = _n_setting_session
	_f.ints[0] = uintptr(user)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 前面の利用者が変わった（セッションのサービスだけが呼べる）。
func SettingSession(user uint32) (_err error) {
	_r := n_setting_session(user)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 機械の名前（RFC 1123 2.1 のホスト名のラベル、63 byte まで）を name に容量まで書き、全部の byte の数を返す。最初の起動で
// 網のサービスが名を付ける前は not_ready。変わったことは setting_watch(setting_domain network、setting_machine_name) で聞く。
func n_machine_name(name unsafe.Pointer, name_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_machine_name
	_f.ints[0] = uintptr(name)
	_f.ints[1] = uintptr(name_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(name)
	return int64(_f.ret)
}

// 機械の名前（RFC 1123 2.1 のホスト名のラベル、63 byte まで）を name に容量まで書き、全部の byte の数を返す。最初の起動で
// 網のサービスが名を付ける前は not_ready。変わったことは setting_watch(setting_domain network、setting_machine_name) で聞く。
func MachineName(name []byte) (_v0 uint64, _err error) {
	_r := n_machine_name(unsafe.Pointer(unsafe.SliceData(name)), uint64(len(name)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// カーネルが今効かせている値を value に容量まで書き、全部の byte の数を返す。
func n_setting_effective(domain SettingDomain, key uint32, value unsafe.Pointer, value_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_setting_effective
	_f.ints[0] = uintptr(domain)
	_f.ints[1] = uintptr(key)
	_f.ints[2] = uintptr(value)
	_f.ints[3] = uintptr(value_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(value)
	return int64(_f.ret)
}

// カーネルが今効かせている値を value に容量まで書き、全部の byte の数を返す。
func SettingEffective(domain SettingDomain, key uint32, value []uint8) (_v0 uint64, _err error) {
	_r := n_setting_effective(domain, key, unsafe.Pointer(unsafe.SliceData(value)), uint64(len(value)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// カーネルに持ち主のある鍵のうち、(domain, key) かその後で一番前のものの宣言。(boot, 0) から始めて答えの key + 1 を次に
// 問えば全部を読める。もう無ければ not_found。
func n_setting_describe(domain SettingDomain, key uint32, desc unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_setting_describe
	_f.ints[0] = uintptr(domain)
	_f.ints[1] = uintptr(key)
	_f.ints[2] = uintptr(desc)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(desc)
	return int64(_f.ret)
}

// カーネルに持ち主のある鍵のうち、(domain, key) かその後で一番前のものの宣言。(boot, 0) から始めて答えの key + 1 を次に
// 問えば全部を読める。もう無ければ not_found。
func SettingDescribe(domain SettingDomain, key uint32, desc *SettingDesc) (_err error) {
	if desc != nil {
		desc.Bytes = uint32(unsafe.Sizeof(*desc))
	}
	_r := n_setting_describe(domain, key, unsafe.Pointer(desc))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 領域 domain のカーネルの値（setting_effective）が変わると受け取れる見張り。
func n_setting_effective_watch(domain SettingDomain, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_setting_effective_watch
	_f.ints[0] = uintptr(domain)
	_f.ints[1] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 領域 domain のカーネルの値（setting_effective）が変わると受け取れる見張り。
func SettingEffectiveWatch(domain SettingDomain) (_v0 Watch, _err error) {
	var _result Watch
	_r := n_setting_effective_watch(domain, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// プログラムを待たせない効果音：ms ミリ秒の間に hz から hz2 へ滑る音を鳴らす（hz2 が 0 なら hz のまま）。効果音は順に
// 鳴り、流れに収まらない時は鳴らさずに busy を返す。sound_queue より長い音は too_large。音の流れを開けなければ、その
// 結果コード。hz か ms が 0 なら invalid。
func n_sound_effect(hz uint32, hz2 uint32, ms uint32, wave SoundWave) int64 {
	var _f contractFrame
	_f.fn = _n_sound_effect
	_f.ints[0] = uintptr(hz)
	_f.ints[1] = uintptr(hz2)
	_f.ints[2] = uintptr(ms)
	_f.ints[3] = uintptr(wave)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// プログラムを待たせない効果音：ms ミリ秒の間に hz から hz2 へ滑る音を鳴らす（hz2 が 0 なら hz のまま）。効果音は順に
// 鳴り、流れに収まらない時は鳴らさずに busy を返す。sound_queue より長い音は too_large。音の流れを開けなければ、その
// 結果コード。hz か ms が 0 なら invalid。
func SoundEffect(hz uint32, hz2 uint32, ms uint32, wave SoundWave) (_err error) {
	_r := n_sound_effect(hz, hz2, ms, wave)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// path（今のフォルダーからの道か完全な道）の WAV の文書を開く。開けなければ文書を開く結果コード、WAV でないか読めない
// 形の WAV なら unsupported、音の塊が無いか途中で切れていれば corrupt。
func n_wav_open(path unsafe.Pointer, path_bytes uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_wav_open
	_f.ints[0] = uintptr(path)
	_f.ints[1] = uintptr(path_bytes)
	_f.ints[2] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(path)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// path（今のフォルダーからの道か完全な道）の WAV の文書を開く。開けなければ文書を開く結果コード、WAV でないか読めない
// 形の WAV なら unsupported、音の塊が無いか途中で切れていれば corrupt。
func WavOpen(path string) (_v0 Wav, _err error) {
	var _result Wav
	_r := n_wav_open(unsafe.Pointer(unsafe.StringData(path)), uint64(len(path)), unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 読み手を閉じる。
func n_wav_close(wav Wav) {
	var _f contractFrame
	_f.fn = _n_wav_close
	_f.ints[0] = uintptr(wav)
	contractCall(unsafe.Pointer(&_f))
}

// 読み手を閉じる。
func WavClose(wav Wav) {
	n_wav_close(wav)
}

// 文書の形式を format に書く。
func n_wav_info(wav Wav, format unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_wav_info
	_f.ints[0] = uintptr(wav)
	_f.ints[1] = uintptr(format)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(format)
	return int64(_f.ret)
}

// 文書の形式を format に書く。
func WavInfo(wav Wav, format *WavFormat) (_err error) {
	if format != nil {
		format.Bytes = uint32(unsafe.Sizeof(*format))
	}
	_r := n_wav_info(wav, unsafe.Pointer(format))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 次に読む所を文書の frame の番号 frame にする（終わりより後なら終わり）。
func n_wav_seek(wav Wav, frame uint32) {
	var _f contractFrame
	_f.fn = _n_wav_seek
	_f.ints[0] = uintptr(wav)
	_f.ints[1] = uintptr(frame)
	contractCall(unsafe.Pointer(&_f))
}

// 次に読む所を文書の frame の番号 frame にする（終わりより後なら終わり）。
func WavSeek(wav Wav, frame uint32) {
	n_wav_seek(wav, frame)
}

// sound_rate の frame を frames に読み、読んだ数を返す。終わりに着けば容量より少ない。
func n_wav_read(wav Wav, frames unsafe.Pointer, frames_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_wav_read
	_f.ints[0] = uintptr(wav)
	_f.ints[1] = uintptr(frames)
	_f.ints[2] = uintptr(frames_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(frames)
	return int64(_f.ret)
}

// sound_rate の frame を frames に読み、読んだ数を返す。終わりに着けば容量より少ない。
func WavRead(wav Wav, frames []SoundFrame) (_v0 uint64, _err error) {
	_r := n_wav_read(wav, unsafe.Pointer(unsafe.SliceData(frames)), uint64(len(frames)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 文書の frame の番号 frame の時刻（ms）。
func n_wav_ms(wav Wav, frame uint32) uint32 {
	var _f contractFrame
	_f.fn = _n_wav_ms
	_f.ints[0] = uintptr(wav)
	_f.ints[1] = uintptr(frame)
	contractRawCall(unsafe.Pointer(&_f))
	return uint32(_f.ret)
}

// 文書の frame の番号 frame の時刻（ms）。
func WavMs(wav Wav, frame uint32) (_v0 uint32) {
	_r := n_wav_ms(wav, frame)
	_v0 = _r
	return
}

// handle がこのアプリの、端末へつながる流れか。
func n_terminal(handle Handle) uint8 {
	var _f contractFrame
	_f.fn = _n_terminal
	_f.ints[0] = uintptr(int64(handle))
	contractRawCall(unsafe.Pointer(&_f))
	return uint8(_f.ret)
}

// handle がこのアプリの、端末へつながる流れか。
func Terminal(handle Handle) (_v0 bool) {
	_r := n_terminal(handle)
	_v0 = _r != 0
	return
}

// handle がつながる端末の今の大きさ。端末へつながらなければ wrong_kind。
func n_terminal_size(handle Handle, grid unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_terminal_size
	_f.ints[0] = uintptr(int64(handle))
	_f.ints[1] = uintptr(grid)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(grid)
	return int64(_f.ret)
}

// handle がつながる端末の今の大きさ。端末へつながらなければ wrong_kind。
func TerminalSize(handle Handle, grid *TerminalGrid) (_err error) {
	_r := n_terminal_size(handle, unsafe.Pointer(grid))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 端末の Ctrl+C の知らせを受けるチャネル。無ければ not_found。
func n_interrupts(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_interrupts
	_f.ints[0] = uintptr(result)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 端末の Ctrl+C の知らせを受けるチャネル。無ければ not_found。
func Interrupts() (_v0 Channel, _err error) {
	var _result Channel
	_r := n_interrupts(unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 端末の Ctrl+C の知らせを待たずに全部受け取る。一つでもあれば真。
func n_interrupts_take() uint8 {
	var _f contractFrame
	_f.fn = _n_interrupts_take
	contractCall(unsafe.Pointer(&_f))
	return uint8(_f.ret)
}

// 端末の Ctrl+C の知らせを待たずに全部受け取る。一つでもあれば真。
func InterruptsTake() (_v0 bool) {
	_r := n_interrupts_take()
	_v0 = _r != 0
	return
}

// Ctrl+C を自分で扱う間を、知らせを送る者（シェル）に言う：引き受けている間、シェルはこのアプリを止める代わりに知らせを
// 送る。入れ子にでき、数が 0 と 1 の間を動く時だけ知らせのチャネルへ 1 byte（1 は引き受け、0 は返し）を送る。
func n_interrupts_claim() {
	var _f contractFrame
	_f.fn = _n_interrupts_claim
	contractCall(unsafe.Pointer(&_f))
}

// Ctrl+C を自分で扱う間を、知らせを送る者（シェル）に言う：引き受けている間、シェルはこのアプリを止める代わりに知らせを
// 送る。入れ子にでき、数が 0 と 1 の間を動く時だけ知らせのチャネルへ 1 byte（1 は引き受け、0 は返し）を送る。
func InterruptsClaim() {
	n_interrupts_claim()
}

// interrupts_claim を一つ返す。
func n_interrupts_release() {
	var _f contractFrame
	_f.fn = _n_interrupts_release
	contractCall(unsafe.Pointer(&_f))
}

// interrupts_claim を一つ返す。
func InterruptsRelease() {
	n_interrupts_release()
}

// コンソールを文として読む：押下ごとに、それを打ったキーボードの配列の字か、動かすキーの端末の並びになる。書いた byte の
// 数を返す。キーが無ければ not_ready。
func n_console_receive(console Console, text unsafe.Pointer, text_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_console_receive
	_f.ints[0] = uintptr(int64(console))
	_f.ints[1] = uintptr(text)
	_f.ints[2] = uintptr(text_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(text)
	return int64(_f.ret)
}

// コンソールを文として読む：押下ごとに、それを打ったキーボードの配列の字か、動かすキーの端末の並びになる。書いた byte の
// 数を返す。キーが無ければ not_ready。
func ConsoleReceive(console Console, text []uint8) (_v0 uint64, _err error) {
	_r := n_console_receive(console, unsafe.Pointer(unsafe.SliceData(text)), uint64(len(text)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// ConsoleReceiveWait は ConsoleReceive を呼び、進めない間はイベントを w で待って呼び直す。
func ConsoleReceiveWait(w Waiter, console Console, text []uint8) (uint64, error) {
	for {
		_v0, _err := ConsoleReceive(console, text)
		if _err != Error(9) {
			return _v0, _err
		}
		if _err := w.Wait(int32(console), ConsoleReceivable); _err != nil {
			return _v0, _err
		}
	}
}

// 字に訳したキー key（字の符号位置か、窓の事象のキーの値）と修飾の端末（xterm）の byte を bytes にコピーし、全部の byte の
// 数（16 以下）を返す：字は UTF-8（Ctrl は制御文字に、Alt は ESC を前に）、動かすキーと機能キーは制御の並び。端末の形の
// 無いキーは 0。
func n_key_vt_bytes(key uint32, modifiers KeyModifier, bytes unsafe.Pointer, bytes_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_key_vt_bytes
	_f.ints[0] = uintptr(key)
	_f.ints[1] = uintptr(modifiers)
	_f.ints[2] = uintptr(bytes)
	_f.ints[3] = uintptr(bytes_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(bytes)
	return int64(_f.ret)
}

// 字に訳したキー key（字の符号位置か、窓の事象のキーの値）と修飾の端末（xterm）の byte を bytes にコピーし、全部の byte の
// 数（16 以下）を返す：字は UTF-8（Ctrl は制御文字に、Alt は ESC を前に）、動かすキーと機能キーは制御の並び。端末の形の
// 無いキーは 0。
func KeyVtBytes(key uint32, modifiers KeyModifier, bytes []uint8) (_v0 uint64, _err error) {
	_r := n_key_vt_bytes(key, modifiers, unsafe.Pointer(unsafe.SliceData(bytes)), uint64(len(bytes)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 押したキーを字にする。キーが字になるのはここだけで、窓の事象と端末の読みもこれを通る。usage は上の 16 bit が HID の
// usage page、下の 16 bit が usage（0 は鍵の無い字だけの入力で、字は text）、layout は打った装置の配列の番号（窓の事象と
// 端末の鍵の記録の layout。知らない番号は US の配列）、modifiers は押している修飾とロック。
func n_key_translate(usage uint32, text uint32, layout uint32, modifiers KeyModifier, key unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_key_translate
	_f.ints[0] = uintptr(usage)
	_f.ints[1] = uintptr(text)
	_f.ints[2] = uintptr(layout)
	_f.ints[3] = uintptr(modifiers)
	_f.ints[4] = uintptr(key)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(key)
	return int64(_f.ret)
}

// 押したキーを字にする。キーが字になるのはここだけで、窓の事象と端末の読みもこれを通る。usage は上の 16 bit が HID の
// usage page、下の 16 bit が usage（0 は鍵の無い字だけの入力で、字は text）、layout は打った装置の配列の番号（窓の事象と
// 端末の鍵の記録の layout。知らない番号は US の配列）、modifiers は押している修飾とロック。
func KeyTranslate(usage uint32, text uint32, layout uint32, modifiers KeyModifier, key *KeyText) (_err error) {
	_r := n_key_translate(usage, text, layout, modifiers, unsafe.Pointer(key))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 行を一つ読んで line にコピーし、行の byte の数を返す。端末なら字を返して見せ、編集のキーと履歴を受け、カーソルは字の升で
// 動く。行は line の容量まで。入力の終わり（空の行で Ctrl+D）は closed、Ctrl+C（interrupts の知らせ）は行を捨てて
// cancelled。complete は Tab の補い（無ければ Tab は空白）。
func n_line_read(prompt unsafe.Pointer, prompt_bytes uint64, line unsafe.Pointer, line_capacity uint64, options LineOptions, complete uintptr, context unsafe.Pointer, _dispatch func(index uintptr, regs unsafe.Pointer)) int64 {
	_f := new(contractFrame)
	var _stack [1]uintptr
	_f.fn = _n_line_read
	_f.ints[0] = uintptr(prompt)
	_f.ints[1] = uintptr(prompt_bytes)
	_f.ints[2] = uintptr(line)
	_f.ints[3] = uintptr(line_capacity)
	_f.ints[4] = uintptr(options)
	_f.ints[5] = uintptr(complete)
	_stack[0] = uintptr(context)
	_f.stack = unsafe.Pointer(&_stack[0])
	_f.words = 1
	_f.callback = _dispatch
	_f.keep = []unsafe.Pointer{prompt, line, context}
	contractCallbackCall(unsafe.Pointer(_f))
	runtime.KeepAlive(_f)
	return int64(_f.ret)
}

// 行を一つ読んで line にコピーし、行の byte の数を返す。端末なら字を返して見せ、編集のキーと履歴を受け、カーソルは字の升で
// 動く。行は line の容量まで。入力の終わり（空の行で Ctrl+D）は closed、Ctrl+C（interrupts の知らせ）は行を捨てて
// cancelled。complete は Tab の補い（無ければ Tab は空白）。
func LineRead(prompt string, line []byte, options LineOptions, complete LineCompleteFunc) (_v0 uint64, _err error) {
	var _e0 uintptr
	if complete != nil {
		_e0 = contractCallbackEntry(0)
	}
	_r := n_line_read(unsafe.Pointer(unsafe.StringData(prompt)), uint64(len(prompt)), unsafe.Pointer(unsafe.SliceData(line)), uint64(len(line)), options, _e0, nil, func(_index uintptr, _regs unsafe.Pointer) {
		_g := (*contractRegs)(_regs)
		_ = _g
		switch _index {
		case 0:
			if complete == nil {
				return
			}
			_a3 := uint64(_g.ints[3])
			_v := complete(string(unsafe.Slice((*byte)(unsafe.Pointer(_g.ints[1])), _g.ints[2])), _a3, unsafe.Slice((*byte)(unsafe.Pointer(_g.ints[4])), _g.ints[5]))
			_g.ret = uintptr(_v)
		}
	})
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// line_read の履歴の index 番目の行（古い順）を line にコピーし、全部の byte の数を返す。終わりの先は not_found。
func n_line_history(index uint64, line unsafe.Pointer, line_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_line_history
	_f.ints[0] = uintptr(index)
	_f.ints[1] = uintptr(line)
	_f.ints[2] = uintptr(line_capacity)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(line)
	return int64(_f.ret)
}

// line_read の履歴の index 番目の行（古い順）を line にコピーし、全部の byte の数を返す。終わりの先は not_found。
func LineHistory(index uint64, line []byte) (_v0 uint64, _err error) {
	_r := n_line_history(index, unsafe.Pointer(unsafe.SliceData(line)), uint64(len(line)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// スレッドが終わるまで止まり、その記録を片付ける。
func n_thread_join(thread uint32) int64 {
	var _f contractFrame
	_f.fn = _n_thread_join
	_f.ints[0] = uintptr(thread)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// スレッドが終わるまで止まり、その記録を片付ける。
func ThreadJoin(thread uint32) (_err error) {
	_r := n_thread_join(thread)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 誰も thread_join しないと言う。終わったスレッドの記録はすぐ片付く。
func n_thread_detach(thread uint32) int64 {
	var _f contractFrame
	_f.fn = _n_thread_detach
	_f.ints[0] = uintptr(thread)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 誰も thread_join しないと言う。終わったスレッドの記録はすぐ片付く。
func ThreadDetach(thread uint32) (_err error) {
	_r := n_thread_detach(thread)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 呼んだスレッドを終える（スレッドごとの変数の破棄子を走らせる）。戻らない。
func n_thread_exit() {
	var _f contractFrame
	_f.fn = _n_thread_exit
	contractCall(unsafe.Pointer(&_f))
}

// 呼んだスレッドを終える（スレッドごとの変数の破棄子を走らせる）。戻らない。
func ThreadExit() {
	n_thread_exit()
}

// 呼んだスレッドの番号。
func n_thread_id() uint32 {
	var _f contractFrame
	_f.fn = _n_thread_id
	contractRawCall(unsafe.Pointer(&_f))
	return uint32(_f.ret)
}

// 呼んだスレッドの番号。
func ThreadId() (_v0 uint32) {
	_r := n_thread_id()
	_v0 = _r
	return
}

// 呼んだスレッドの、系のスレッドの一覧と報告での名前。31 byte を越えれば、UTF-8 の並びを割らない所で切る。
func n_thread_name(name unsafe.Pointer, name_bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_thread_name
	_f.ints[0] = uintptr(name)
	_f.ints[1] = uintptr(name_bytes)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(name)
	return int64(_f.ret)
}

// 呼んだスレッドの、系のスレッドの一覧と報告での名前。31 byte を越えれば、UTF-8 の並びを割らない所で切る。
func ThreadName(name string) (_err error) {
	_r := n_thread_name(unsafe.Pointer(unsafe.StringData(name)), uint64(len(name)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// アプリのスレッド thread（0 は呼んだスレッド）の級：value は fair では重み、deadline では周期の ns。
func n_thread_schedule(thread uint32, schedule Schedule, value uint64) int64 {
	var _f contractFrame
	_f.fn = _n_thread_schedule
	_f.ints[0] = uintptr(thread)
	_f.ints[1] = uintptr(schedule)
	_f.ints[2] = uintptr(value)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// アプリのスレッド thread（0 は呼んだスレッド）の級：value は fair では重み、deadline では周期の ns。
func ThreadSchedule(thread uint32, schedule Schedule, value uint64) (_err error) {
	_r := n_thread_schedule(thread, schedule, value)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 実時間の予約の能力 capability で、スレッド thread（0 は呼んだスレッド）に締め切りの予約を与える：周期 period_ns、
// 一周期の上限の割合 share（65536 が CPU 一つ）、減らしても残す予約 minimum_reserve_ns（0 は既定）。
func n_thread_schedule_deadline(capability Capability, thread uint32, period_ns uint64, share uint32, minimum_reserve_ns uint64) int64 {
	var _f contractFrame
	_f.fn = _n_thread_schedule_deadline
	_f.ints[0] = uintptr(int64(capability))
	_f.ints[1] = uintptr(thread)
	_f.ints[2] = uintptr(period_ns)
	_f.ints[3] = uintptr(share)
	_f.ints[4] = uintptr(minimum_reserve_ns)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 実時間の予約の能力 capability で、スレッド thread（0 は呼んだスレッド）に締め切りの予約を与える：周期 period_ns、
// 一周期の上限の割合 share（65536 が CPU 一つ）、減らしても残す予約 minimum_reserve_ns（0 は既定）。
func ThreadScheduleDeadline(capability Capability, thread uint32, period_ns uint64, share uint32, minimum_reserve_ns uint64) (_err error) {
	_r := n_thread_schedule_deadline(capability, thread, period_ns, share, minimum_reserve_ns)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// スレッド thread（0 は呼んだスレッド）の統計。
func n_thread_stats(thread uint32, usage unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_thread_stats
	_f.ints[0] = uintptr(thread)
	_f.ints[1] = uintptr(usage)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(usage)
	return int64(_f.ret)
}

// スレッド thread（0 は呼んだスレッド）の統計。
func ThreadStats(thread uint32, usage *ThreadUsage) (_err error) {
	if usage != nil {
		usage.Bytes = uint32(unsafe.Sizeof(*usage))
	}
	_r := n_thread_stats(thread, unsafe.Pointer(usage))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 呼んだスレッドの stack の番地の範囲 [low, high)。
func n_thread_stack_bounds(low unsafe.Pointer, high unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_thread_stack_bounds
	_f.ints[0] = uintptr(low)
	_f.ints[1] = uintptr(high)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(low)
	runtime.KeepAlive(high)
	return int64(_f.ret)
}

// 呼んだスレッドの stack の番地の範囲 [low, high)。
func ThreadStackBounds() (_v0 uint64, _v1 uint64, _err error) {
	var _o0 uint64
	var _o1 uint64
	_r := n_thread_stack_bounds(unsafe.Pointer(&_o0), unsafe.Pointer(&_o1))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _o0
	_v1 = _o1
	return
}

// 番地 address の 4 byte の語が expected の間、until まで眠る。起こすのは wake_address。語が expected でなくなっていれば
// not_ready、アプリが止められれば stopped。
func n_wait_on_address(address uint64, expected uint32, until uint64) int64 {
	var _f contractFrame
	_f.fn = _n_wait_on_address
	_f.ints[0] = uintptr(address)
	_f.ints[1] = uintptr(expected)
	_f.ints[2] = uintptr(until)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 番地 address の 4 byte の語が expected の間、until まで眠る。起こすのは wake_address。語が expected でなくなっていれば
// not_ready、アプリが止められれば stopped。
func WaitOnAddress(address uint64, expected uint32, until uint64) (_err error) {
	_r := n_wait_on_address(address, expected, until)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 8 byte の語の wait_on_address。同じ番地の wake_address で起きる。
func n_wait_on_address64(address uint64, expected uint64, until uint64) int64 {
	var _f contractFrame
	_f.fn = _n_wait_on_address64
	_f.ints[0] = uintptr(address)
	_f.ints[1] = uintptr(expected)
	_f.ints[2] = uintptr(until)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 8 byte の語の wait_on_address。同じ番地の wake_address で起きる。
func WaitOnAddress64(address uint64, expected uint64, until uint64) (_err error) {
	_r := n_wait_on_address64(address, expected, until)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 番地 address で待つスレッドを count まで起こし（0 は全部）、起こした数を返す。
func n_wake_address(address uint64, count uint32) int64 {
	var _f contractFrame
	_f.fn = _n_wake_address
	_f.ints[0] = uintptr(address)
	_f.ints[1] = uintptr(count)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 番地 address で待つスレッドを count まで起こし（0 は全部）、起こした数を返す。
func WakeAddress(address uint64, count uint32) (_v0 uint32, _err error) {
	_r := n_wake_address(address, count)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint32(_r)
	return
}

// ほかのスレッドへ CPU を譲る。
func n_yield() {
	var _f contractFrame
	_f.fn = _n_yield
	contractCall(unsafe.Pointer(&_f))
}

// ほかのスレッドへ CPU を譲る。
func Yield() {
	n_yield()
}

// until まで眠る。締め切りに着くと timeout で戻る。アプリが止められれば stopped。
func n_sleep_until(until uint64) int64 {
	var _f contractFrame
	_f.fn = _n_sleep_until
	_f.ints[0] = uintptr(until)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// until まで眠る。締め切りに着くと timeout で戻る。アプリが止められれば stopped。
func SleepUntil(until uint64) (_err error) {
	_r := n_sleep_until(until)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 呼んだスレッドが今走る CPU の番号。0 が最初の CPU で、processors の detected より小さい。返った直後に別の CPU へ
// 移されうるので、CPU ごとの溜めを選ぶ目安にだけ使い、排他の根拠にしない。
func n_cpu_index() uint32 {
	var _f contractFrame
	_f.fn = _n_cpu_index
	contractRawCall(unsafe.Pointer(&_f))
	return uint32(_f.ret)
}

// 呼んだスレッドが今走る CPU の番号。0 が最初の CPU で、processors の detected より小さい。返った直後に別の CPU へ
// 移されうるので、CPU ごとの溜めを選ぶ目安にだけ使い、排他の根拠にしない。
func CpuIndex() (_v0 uint32) {
	_r := n_cpu_index()
	_v0 = _r
	return
}

// 記憶の語か時計を回って待つ輪の一回ごとに呼ぶ：回って待っていると CPU に知らせる（同じ core のほかのスレッドへ実行の
// 資源を譲り、電力を下げうる）。止まる長さは短く、決まらない。長く待つなら wait_on_address で眠る。
func n_cpu_spin_hint() {
	var _f contractFrame
	_f.fn = _n_cpu_spin_hint
	contractRawCall(unsafe.Pointer(&_f))
}

// 記憶の語か時計を回って待つ輪の一回ごとに呼ぶ：回って待っていると CPU に知らせる（同じ core のほかのスレッドへ実行の
// 資源を譲り、電力を下げうる）。止まる長さは短く、決まらない。長く待つなら wait_on_address で眠る。
func CpuSpinHint() {
	n_cpu_spin_hint()
}

// 柵：前の読み書きを全部、後の読み書きより先に記憶と装置に見せる。記憶の型（write-back、uncached と write-combining の
// マップ、装置の記憶）によらない。C の atomic_thread_fence は装置の記憶と write-combining のマップの順を約束しない。
func n_cpu_fence_all() {
	var _f contractFrame
	_f.fn = _n_cpu_fence_all
	contractRawCall(unsafe.Pointer(&_f))
}

// 柵：前の読み書きを全部、後の読み書きより先に記憶と装置に見せる。記憶の型（write-back、uncached と write-combining の
// マップ、装置の記憶）によらない。C の atomic_thread_fence は装置の記憶と write-combining のマップの順を約束しない。
func CpuFenceAll() {
	n_cpu_fence_all()
}

// 柵：前の読みを後の読みより先に。
func n_cpu_fence_reads() {
	var _f contractFrame
	_f.fn = _n_cpu_fence_reads
	contractRawCall(unsafe.Pointer(&_f))
}

// 柵：前の読みを後の読みより先に。
func CpuFenceReads() {
	n_cpu_fence_reads()
}

// 柵：前の書きを後の書きより先に。
func n_cpu_fence_writes() {
	var _f contractFrame
	_f.fn = _n_cpu_fence_writes
	contractRawCall(unsafe.Pointer(&_f))
}

// 柵：前の書きを後の書きより先に。
func CpuFenceWrites() {
	n_cpu_fence_writes()
}

// JIT のコードのスレッドごとの変数：大きさ bytes、アラインメント align（2 の冪）のブロックを全部のスレッド（後で作る
// スレッドも）に作り、頭に initial をコピーして残りを 0 にし、TLS の番号（1 以上）を返す。JIT は作ったコードの TLS の
// ディスクリプターの 2 語目に「番号 << 32 | ブロックの中のオフセット」を、1 語目に __nos_tls_resolve の番地を置く。
func n_tls_module_create(bytes uint64, align uint64, initial unsafe.Pointer, initial_count uint64) int64 {
	var _f contractFrame
	_f.fn = _n_tls_module_create
	_f.ints[0] = uintptr(bytes)
	_f.ints[1] = uintptr(align)
	_f.ints[2] = uintptr(initial)
	_f.ints[3] = uintptr(initial_count)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(initial)
	return int64(_f.ret)
}

// JIT のコードのスレッドごとの変数：大きさ bytes、アラインメント align（2 の冪）のブロックを全部のスレッド（後で作る
// スレッドも）に作り、頭に initial をコピーして残りを 0 にし、TLS の番号（1 以上）を返す。JIT は作ったコードの TLS の
// ディスクリプターの 2 語目に「番号 << 32 | ブロックの中のオフセット」を、1 語目に __nos_tls_resolve の番地を置く。
func TlsModuleCreate(bytes uint64, align uint64, initial []uint8) (_v0 uint32, _err error) {
	_r := n_tls_module_create(bytes, align, unsafe.Pointer(unsafe.SliceData(initial)), uint64(len(initial)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint32(_r)
	return
}

// 番号を使うコードを全部捨てた後に呼び、全部のスレッドのブロックを放して番号を返す。
func n_tls_module_release(number uint32) int64 {
	var _f contractFrame
	_f.fn = _n_tls_module_release
	_f.ints[0] = uintptr(number)
	contractCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 番号を使うコードを全部捨てた後に呼び、全部のスレッドのブロックを放して番号を返す。
func TlsModuleRelease(number uint32) (_err error) {
	_r := n_tls_module_release(number)
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 単調時計：機械が眠る間は止まる。締め切りはどれもこの時計の上にある。
func n_clock_monotonic() uint64 {
	var _f contractFrame
	_f.fn = _n_clock_monotonic
	contractRawCall(unsafe.Pointer(&_f))
	return uint64(_f.ret)
}

// 単調時計：機械が眠る間は止まる。締め切りはどれもこの時計の上にある。
func ClockMonotonic() (_v0 uint64) {
	_r := n_clock_monotonic()
	_v0 = _r
	return
}

// 起動からの時計：眠りの間も進む。
func n_clock_boot() uint64 {
	var _f contractFrame
	_f.fn = _n_clock_boot
	contractRawCall(unsafe.Pointer(&_f))
	return uint64(_f.ret)
}

// 起動からの時計：眠りの間も進む。
func ClockBoot() (_v0 uint64) {
	_r := n_clock_boot()
	_v0 = _r
	return
}

// 壁時計（1970-01-01T00:00:00Z からの ns）。
func n_clock_wall() int64 {
	var _f contractFrame
	_f.fn = _n_clock_wall
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 壁時計（1970-01-01T00:00:00Z からの ns）。
func ClockWall() (_v0 int64) {
	_r := n_clock_wall()
	_v0 = _r
	return
}

// TSC の一秒の数。
func n_clock_tsc_hz() uint64 {
	var _f contractFrame
	_f.fn = _n_clock_tsc_hz
	contractRawCall(unsafe.Pointer(&_f))
	return uint64(_f.ret)
}

// TSC の一秒の数。
func ClockTscHz() (_v0 uint64) {
	_r := n_clock_tsc_hz()
	_v0 = _r
	return
}

// 今から ns 後の締め切り（時計の終わりを越えれば clock_never）。
func n_clock_after(ns uint64) uint64 {
	var _f contractFrame
	_f.fn = _n_clock_after
	_f.ints[0] = uintptr(ns)
	contractRawCall(unsafe.Pointer(&_f))
	return uint64(_f.ret)
}

// 今から ns 後の締め切り（時計の終わりを越えれば clock_never）。
func ClockAfter(ns uint64) (_v0 uint64) {
	_r := n_clock_after(ns)
	_v0 = _r
	return
}

// 機械の地方時（RTC が持つ日付）が壁時計より進んでいる ns。zone に RTC の時間帯（UTC からの分。分からなければ 2047）を
// 書く：分かれば答えは −zone 分、分からなければ RTC の読みと壁時計の差、RTC が無ければ 0。
func n_clock_machine_offset(zone unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_clock_machine_offset
	_f.ints[0] = uintptr(zone)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(zone)
	return int64(_f.ret)
}

// 機械の地方時（RTC が持つ日付）が壁時計より進んでいる ns。zone に RTC の時間帯（UTC からの分。分からなければ 2047）を
// 書く：分かれば答えは −zone 分、分からなければ RTC の読みと壁時計の差、RTC が無ければ 0。
func ClockMachineOffset() (_v0 int64, _v1 int32) {
	var _o0 int32
	_r := n_clock_machine_offset(unsafe.Pointer(&_o0))
	_v0 = _r
	_v1 = _o0
	return
}

// 壁時計か機械の地方時が、時の進みのほかに動くと受け取れる見張り。時計を見せるプログラムは、これで描き直しと分の境の
// 期限を置き直す。
func n_clock_watch(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_clock_watch
	_f.ints[0] = uintptr(result)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// 壁時計か機械の地方時が、時の進みのほかに動くと受け取れる見張り。時計を見せるプログラムは、これで描き直しと分の境の
// 期限を置き直す。
func ClockWatch() (_v0 Watch, _err error) {
	var _result Watch
	_r := n_clock_watch(unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 利用者の時間帯：設定（領域 time の setting_time_zone）の tz の名か、空（自動）なら機械の地方時を分に丸めた固定の差。
// 設定が変わると次の呼び出しから新しい時間帯を返す。変わっていなければカーネルに入らない。設定のサービスにつながらない
// プロセスでは自動。
func n_time_zone_user(zone unsafe.Pointer) {
	var _f contractFrame
	_f.fn = _n_time_zone_user
	_f.ints[0] = uintptr(zone)
	contractCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(zone)
}

// 利用者の時間帯：設定（領域 time の setting_time_zone）の tz の名か、空（自動）なら機械の地方時を分に丸めた固定の差。
// 設定が変わると次の呼び出しから新しい時間帯を返す。変わっていなければカーネルに入らない。設定のサービスにつながらない
// プロセスでは自動。
func TimeZoneUser(zone *TimeZone) {
	n_time_zone_user(unsafe.Pointer(zone))
}

// tz の名の時間帯（大小を問わない。別名は先の時間帯）。
func n_time_zone_find(name unsafe.Pointer, name_bytes uint64, zone unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_time_zone_find
	_f.ints[0] = uintptr(name)
	_f.ints[1] = uintptr(name_bytes)
	_f.ints[2] = uintptr(zone)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(name)
	runtime.KeepAlive(zone)
	return int64(_f.ret)
}

// tz の名の時間帯（大小を問わない。別名は先の時間帯）。
func TimeZoneFind(name string, zone *TimeZone) (_err error) {
	_r := n_time_zone_find(unsafe.Pointer(unsafe.StringData(name)), uint64(len(name)), unsafe.Pointer(zone))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// time_zone_find が受け取る index 番目の名（表の時間帯の名、続いて別名）を name に写し、全部の byte の数を返す。終わりの
// 後は not_found。
func n_time_zone_name_at(index uint64, name unsafe.Pointer, name_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_time_zone_name_at
	_f.ints[0] = uintptr(index)
	_f.ints[1] = uintptr(name)
	_f.ints[2] = uintptr(name_capacity)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(name)
	return int64(_f.ret)
}

// time_zone_find が受け取る index 番目の名（表の時間帯の名、続いて別名）を name に写し、全部の byte の数を返す。終わりの
// 後は not_found。
func TimeZoneNameAt(index uint64, name []byte) (_v0 uint64, _err error) {
	_r := n_time_zone_name_at(index, unsafe.Pointer(unsafe.SliceData(name)), uint64(len(name)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// 名："Asia/Tokyo"。固定の差は ECMA-402 の形 "+09:00"。
func n_time_zone_name(zone unsafe.Pointer, name unsafe.Pointer, name_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_time_zone_name
	_f.ints[0] = uintptr(zone)
	_f.ints[1] = uintptr(name)
	_f.ints[2] = uintptr(name_capacity)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(zone)
	runtime.KeepAlive(name)
	return int64(_f.ret)
}

// 名："Asia/Tokyo"。固定の差は ECMA-402 の形 "+09:00"。
func TimeZoneName(zone *TimeZone, name []byte) (_v0 uint64, _err error) {
	_r := n_time_zone_name(unsafe.Pointer(zone), unsafe.Pointer(unsafe.SliceData(name)), uint64(len(name)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

// UTC の秒 utc_seconds の時の地方時の型。
func n_time_zone_offset(zone unsafe.Pointer, utc_seconds int64, offset unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_time_zone_offset
	_f.ints[0] = uintptr(zone)
	_f.ints[1] = uintptr(int64(utc_seconds))
	_f.ints[2] = uintptr(offset)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(zone)
	runtime.KeepAlive(offset)
	return int64(_f.ret)
}

// UTC の秒 utc_seconds の時の地方時の型。
func TimeZoneOffset(zone *TimeZone, utc_seconds int64, offset *TimeZoneType) (_err error) {
	_r := n_time_zone_offset(unsafe.Pointer(zone), utc_seconds, unsafe.Pointer(offset))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// 地方時の秒（地方時の日付と時刻を UTC と読んだ秒）local_seconds になる UTC の秒。local_seconds は ±2^55（約 11 億年）に
// 寄せて読む。
func n_time_zone_instants(zone unsafe.Pointer, local_seconds int64, instants unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_time_zone_instants
	_f.ints[0] = uintptr(zone)
	_f.ints[1] = uintptr(int64(local_seconds))
	_f.ints[2] = uintptr(instants)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(zone)
	runtime.KeepAlive(instants)
	return int64(_f.ret)
}

// 地方時の秒（地方時の日付と時刻を UTC と読んだ秒）local_seconds になる UTC の秒。local_seconds は ±2^55（約 11 億年）に
// 寄せて読む。
func TimeZoneInstants(zone *TimeZone, local_seconds int64, instants *TimeZoneLocal) (_err error) {
	_r := n_time_zone_instants(unsafe.Pointer(zone), local_seconds, unsafe.Pointer(instants))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// utc_seconds の後で最初に地方時の型が変わる UTC の秒。もう変わらなければ i64 の最大。
func n_time_zone_transition_after(zone unsafe.Pointer, utc_seconds int64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_time_zone_transition_after
	_f.ints[0] = uintptr(zone)
	_f.ints[1] = uintptr(int64(utc_seconds))
	_f.ints[2] = uintptr(result)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(zone)
	runtime.KeepAlive(result)
	return int64(_f.ret)
}

// utc_seconds の後で最初に地方時の型が変わる UTC の秒。もう変わらなければ i64 の最大。
func TimeZoneTransitionAfter(zone *TimeZone, utc_seconds int64) (_v0 int64, _err error) {
	var _result int64
	_r := n_time_zone_transition_after(unsafe.Pointer(zone), utc_seconds, unsafe.Pointer(&_result))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = _result
	return
}

// 設定の窓の一覧の index 番目の時間帯（tz の zone1970.tab の場所の時間帯と UTC。名の順）。終わりの後は not_found。
func n_time_zone_listed(index uint64, zone unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_time_zone_listed
	_f.ints[0] = uintptr(index)
	_f.ints[1] = uintptr(zone)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(zone)
	return int64(_f.ret)
}

// 設定の窓の一覧の index 番目の時間帯（tz の zone1970.tab の場所の時間帯と UTC。名の順）。終わりの後は not_found。
func TimeZoneListed(index uint64, zone *TimeZone) (_err error) {
	_r := n_time_zone_listed(index, unsafe.Pointer(zone))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	return
}

// その時間帯を使う国の英語の名（", " で区切る）。一覧に無い時間帯、UTC、固定の差は 0 byte。
func n_time_zone_countries(zone unsafe.Pointer, countries unsafe.Pointer, countries_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_time_zone_countries
	_f.ints[0] = uintptr(zone)
	_f.ints[1] = uintptr(countries)
	_f.ints[2] = uintptr(countries_capacity)
	contractRawCall(unsafe.Pointer(&_f))
	runtime.KeepAlive(zone)
	runtime.KeepAlive(countries)
	return int64(_f.ret)
}

// その時間帯を使う国の英語の名（", " で区切る）。一覧に無い時間帯、UTC、固定の差は 0 byte。
func TimeZoneCountries(zone *TimeZone, countries []byte) (_v0 uint64, _err error) {
	_r := n_time_zone_countries(unsafe.Pointer(zone), unsafe.Pointer(unsafe.SliceData(countries)), uint64(len(countries)))
	if _r < 0 {
		_err = Error(-_r)
		return
	}
	_v0 = uint64(_r)
	return
}

