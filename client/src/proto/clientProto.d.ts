import * as $protobuf from "protobufjs";
import Long = require("long");
/** Namespace simplegoactor. */
export namespace simplegoactor {

    /** Namespace client. */
    namespace client {

        /** MsgId enum. */
        enum MsgId {
            MSG_ID_NONE = 0,
            HEART_REQ = 101,
            HEART_RESP = 102,
            PLAYER_LOGIN_REQ = 103,
            PLAYER_LOGIN_RESP = 104,
            PLAYER_INFO_PUSH = 130,
            ACCOUNT_KICKED_PUSH = 132,
            SLG_SERVER_REDIRECT_PUSH = 134,
            CLOCK_SYNC_PUSH = 136,
            BAG_INFO_REQ = 201,
            BAG_INFO_RESP = 202,
            ITEM_USE_REQ = 203,
            ITEM_USE_RESP = 204,
            BAG_UPDATE_PUSH = 230,
            SLG_CITY_INFO_REQ = 1001,
            SLG_CITY_INFO_RESP = 1002,
            SLG_RESOURCE_COLLECT_REQ = 1003,
            SLG_RESOURCE_COLLECT_RESP = 1004,
            SLG_BUILD_UPGRADE_REQ = 1005,
            SLG_BUILD_UPGRADE_RESP = 1006,
            SLG_QUEUE_SPEEDUP_REQ = 1007,
            SLG_QUEUE_SPEEDUP_RESP = 1008,
            SLG_TECH_RESEARCH_REQ = 1009,
            SLG_TECH_RESEARCH_RESP = 1010,
            SLG_TRAIN_TROOP_REQ = 1011,
            SLG_TRAIN_TROOP_RESP = 1012,
            SLG_HEAL_WOUNDED_REQ = 1013,
            SLG_HEAL_WOUNDED_RESP = 1014,
            SLG_HERO_RECRUIT_REQ = 1015,
            SLG_HERO_RECRUIT_RESP = 1016,
            SLG_HERO_UPGRADE_REQ = 1017,
            SLG_HERO_UPGRADE_RESP = 1018,
            SLG_HERO_STAR_UP_REQ = 1019,
            SLG_HERO_STAR_UP_RESP = 1020,
            SLG_HERO_SKILL_UP_REQ = 1021,
            SLG_HERO_SKILL_UP_RESP = 1022,
            SLG_FORMATION_SAVE_REQ = 1023,
            SLG_FORMATION_SAVE_RESP = 1024,
            SLG_CITY_UPDATE_PUSH = 1080,
            SLG_QUEUE_FINISH_PUSH = 1082,
            SLG_ATTR_UPDATE_PUSH = 1084,
            SLG_VIEWPORT_SUBSCRIBE_REQ = 1101,
            SLG_VIEWPORT_SUBSCRIBE_RESP = 1102,
            SLG_OBJ_DETAIL_REQ = 1103,
            SLG_OBJ_DETAIL_RESP = 1104,
            SLG_MAP_SEARCH_REQ = 1105,
            SLG_MAP_SEARCH_RESP = 1106,
            SLG_MARCH_CREATE_REQ = 1107,
            SLG_MARCH_CREATE_RESP = 1108,
            SLG_MARCH_REDIRECT_REQ = 1109,
            SLG_MARCH_REDIRECT_RESP = 1110,
            SLG_MARCH_SPEEDUP_REQ = 1111,
            SLG_MARCH_SPEEDUP_RESP = 1112,
            SLG_MARCH_RECALL_REQ = 1113,
            SLG_MARCH_RECALL_RESP = 1114,
            SLG_SCOUT_REQ = 1115,
            SLG_SCOUT_RESP = 1116,
            SLG_CITY_RELOCATE_REQ = 1117,
            SLG_CITY_RELOCATE_RESP = 1118,
            SLG_PEACE_SHIELD_REQ = 1119,
            SLG_PEACE_SHIELD_RESP = 1120,
            SLG_BOOKMARK_OP_REQ = 1121,
            SLG_BOOKMARK_OP_RESP = 1122,
            SLG_RALLY_LIST_REQ = 1123,
            SLG_RALLY_LIST_RESP = 1124,
            SLG_RALLY_CREATE_REQ = 1125,
            SLG_RALLY_CREATE_RESP = 1126,
            SLG_RALLY_JOIN_REQ = 1127,
            SLG_RALLY_JOIN_RESP = 1128,
            SLG_RALLY_KICK_CANCEL_REQ = 1129,
            SLG_RALLY_KICK_CANCEL_RESP = 1130,
            SLG_WONDER_INFO_REQ = 1131,
            SLG_WONDER_INFO_RESP = 1132,
            SLG_MONSTER_SIEGE_START_REQ = 1133,
            SLG_MONSTER_SIEGE_START_RESP = 1134,
            SLG_VIEWPORT_SNAPSHOT_PUSH = 1180,
            SLG_MAP_DELTA_PUSH = 1182,
            SLG_BATTLE_FRAME_PUSH = 1184,
            SLG_ATTACK_WARN_PUSH = 1186,
            SLG_MACRO_MAP_PUSH = 1188,
            SLG_MIGRATE_PREVIEW_REQ = 1201,
            SLG_MIGRATE_PREVIEW_RESP = 1202,
            SLG_MIGRATE_SERVER_REQ = 1203,
            SLG_MIGRATE_SERVER_RESP = 1204,
            SLG_KVK_INFO_REQ = 1205,
            SLG_KVK_INFO_RESP = 1206,
            SLG_KVK_ENTER_REQ = 1207,
            SLG_KVK_ENTER_RESP = 1208,
            SLG_KVK_EXIT_REQ = 1209,
            SLG_KVK_EXIT_RESP = 1210,
            SLG_KVK_STATE_PUSH = 1280,
            ALLIANCE_LIST_REQ = 1301,
            ALLIANCE_LIST_RESP = 1302,
            ALLIANCE_INFO_REQ = 1303,
            ALLIANCE_INFO_RESP = 1304,
            ALLIANCE_CREATE_REQ = 1305,
            ALLIANCE_CREATE_RESP = 1306,
            ALLIANCE_APPLY_REQ = 1307,
            ALLIANCE_APPLY_RESP = 1308,
            ALLIANCE_APPROVE_REQ = 1309,
            ALLIANCE_APPROVE_RESP = 1310,
            ALLIANCE_LEAVE_KICK_REQ = 1311,
            ALLIANCE_LEAVE_KICK_RESP = 1312,
            ALLIANCE_SET_RANK_REQ = 1313,
            ALLIANCE_SET_RANK_RESP = 1314,
            ALLIANCE_HELP_LIST_REQ = 1315,
            ALLIANCE_HELP_LIST_RESP = 1316,
            ALLIANCE_HELP_REQUEST_REQ = 1317,
            ALLIANCE_HELP_REQUEST_RESP = 1318,
            ALLIANCE_HELP_CLICK_REQ = 1319,
            ALLIANCE_HELP_CLICK_RESP = 1320,
            ALLIANCE_TECH_DONATE_REQ = 1321,
            ALLIANCE_TECH_DONATE_RESP = 1322,
            ALLIANCE_FLAG_BUILD_REQ = 1323,
            ALLIANCE_FLAG_BUILD_RESP = 1324,
            ALLIANCE_UPDATE_PUSH = 1380,
            MAIL_LIST_REQ = 1401,
            MAIL_LIST_RESP = 1402,
            MAIL_READ_REQ = 1403,
            MAIL_READ_RESP = 1404,
            MAIL_CLAIM_REQ = 1405,
            MAIL_CLAIM_RESP = 1406,
            MAIL_DELETE_REQ = 1407,
            MAIL_DELETE_RESP = 1408,
            MAIL_NEW_PUSH = 1480,
            RANK_LIST_REQ = 1501,
            RANK_LIST_RESP = 1502,
            CHAT_HISTORY_REQ = 1551,
            CHAT_HISTORY_RESP = 1552,
            CHAT_SEND_REQ = 1553,
            CHAT_SEND_RESP = 1554,
            CHAT_MSG_PUSH = 1580
        }

        /** ErrorCode enum. */
        enum ErrorCode {
            ERROR_CODE_OK = 0,
            ERROR_CODE_UNKNOWN = 1,
            ERROR_CODE_INVALID_PARAM = 2,
            ERROR_CODE_NOT_LOGGED_IN = 3,
            ERROR_CODE_SERVICE_UNAVAILABLE = 4,
            ERROR_CODE_CONFIG_NOT_FOUND = 5,
            LOGIN_ALREADY_LOGIN = 101,
            LOGIN_INVALID_ACCOUNT = 102,
            LOGIN_SECTOR_NOT_FOUND = 103,
            LOGIN_PLAYER_ALREADY_ONLINE = 104,
            LOGIN_TRANSFER_TOKEN_INVALID = 105,
            LOGIN_KVK_DIRECT_FORBIDDEN = 106,
            LOGIN_PLAYER_TRANSFERRING = 107,
            BAG_ITEM_NOT_FOUND = 201,
            BAG_ITEM_NOT_ENOUGH = 202,
            BAG_ITEM_NOT_USABLE = 203,
            SLG_RES_NOT_ENOUGH = 1001,
            SLG_BUILDING_MAX_LEVEL = 1002,
            SLG_BUILDING_PREREQ_NOT_MET = 1003,
            SLG_QUEUE_BUSY = 1004,
            SLG_QUEUE_NOT_FOUND = 1005,
            SLG_TECH_MAX_LEVEL = 1006,
            SLG_TECH_PREREQ_NOT_MET = 1007,
            SLG_UNIT_LOCKED = 1008,
            SLG_NO_WOUNDED_TROOPS = 1009,
            SLG_HERO_NOT_OWNED = 1010,
            SLG_HERO_ALREADY_OWNED = 1011,
            SLG_HERO_MAX_STAR = 1012,
            SLG_HERO_MAX_SKILL = 1013,
            SLG_HERO_DEPLOYED = 1014,
            SLG_MARCH_LIMIT_REACHED = 1101,
            SLG_TROOP_NOT_ENOUGH = 1102,
            SLG_STAMINA_NOT_ENOUGH = 1103,
            SLG_TARGET_INVALID = 1104,
            SLG_TARGET_SHIELDED = 1105,
            SLG_TARGET_IS_ALLY = 1106,
            SLG_TROOP_NOT_FOUND = 1107,
            SLG_RELOCATE_BLOCKED = 1108,
            SLG_RELOCATE_HAS_MARCH = 1109,
            SLG_RALLY_NOT_FOUND = 1110,
            SLG_RALLY_FULL = 1111,
            SLG_RALLY_NO_PERMISSION = 1112,
            SLG_MIGRATE_SAME_SECTOR = 1201,
            SLG_MIGRATE_NEED_LEAVE_ALLIANCE = 1202,
            SLG_MIGRATE_HAS_ACTIVE_MARCH = 1203,
            SLG_MIGRATE_COOLDOWN = 1204,
            SLG_MIGRATE_TARGET_HAS_ROLE = 1205,
            SLG_MIGRATE_TARGET_UNAVAILABLE = 1206,
            SLG_MIGRATE_FORBIDDEN_IN_KVK = 1207,
            SLG_KVK_NOT_FIGHTING = 1208,
            SLG_KVK_ALREADY_IN = 1209,
            SLG_KVK_NOT_IN = 1210,
            ALLIANCE_NOT_FOUND = 1301,
            ALLIANCE_ALREADY_IN = 1302,
            ALLIANCE_NOT_IN = 1303,
            ALLIANCE_NAME_EXISTS = 1304,
            ALLIANCE_NAME_INVALID = 1305,
            ALLIANCE_FULL = 1306,
            ALLIANCE_NO_PERMISSION = 1307,
            ALLIANCE_LEADER_CANNOT_LEAVE = 1308,
            ALLIANCE_APPLY_NOT_FOUND = 1309,
            ALLIANCE_HELP_ALREADY_SENT = 1310,
            ALLIANCE_CROSS_SECTOR_FORBIDDEN = 1311,
            ALLIANCE_FLAG_LIMIT_REACHED = 1312,
            MAIL_NOT_FOUND = 1401,
            MAIL_ALREADY_CLAIMED = 1402,
            MAIL_NO_ATTACHMENT = 1403,
            RANK_TYPE_INVALID = 1501,
            CHAT_CONTENT_INVALID = 1551,
            CHAT_CHANNEL_FORBIDDEN = 1552
        }

        /** Properties of a ClientMsg. */
        interface IClientMsg {

            /** ClientMsg msg_id */
            msg_id?: (number|null);

            /** ClientMsg seq */
            seq?: (number|null);

            /** ClientMsg body */
            body?: (Uint8Array|null);
        }

        /** Represents a ClientMsg. */
        class ClientMsg implements IClientMsg {

            /**
             * Constructs a new ClientMsg.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IClientMsg);

            /** ClientMsg msg_id. */
            public msg_id: number;

            /** ClientMsg seq. */
            public seq: number;

            /** ClientMsg body. */
            public body: Uint8Array;

            /**
             * Creates a new ClientMsg instance using the specified properties.
             * @param [properties] Properties to set
             * @returns ClientMsg instance
             */
            public static create(properties?: simplegoactor.client.IClientMsg): simplegoactor.client.ClientMsg;

            /**
             * Encodes the specified ClientMsg message. Does not implicitly {@link simplegoactor.client.ClientMsg.verify|verify} messages.
             * @param message ClientMsg message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IClientMsg, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified ClientMsg message, length delimited. Does not implicitly {@link simplegoactor.client.ClientMsg.verify|verify} messages.
             * @param message ClientMsg message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IClientMsg, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a ClientMsg message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns ClientMsg
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.ClientMsg;

            /**
             * Decodes a ClientMsg message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns ClientMsg
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.ClientMsg;

            /**
             * Verifies a ClientMsg message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a ClientMsg message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns ClientMsg
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.ClientMsg;

            /**
             * Creates a plain object from a ClientMsg message. Also converts values to other types if specified.
             * @param message ClientMsg
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.ClientMsg, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this ClientMsg to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for ClientMsg
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an ItemStack. */
        interface IItemStack {

            /** ItemStack item_id */
            item_id?: (number|null);

            /** ItemStack count */
            count?: (number|Long|null);
        }

        /** Represents an ItemStack. */
        class ItemStack implements IItemStack {

            /**
             * Constructs a new ItemStack.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IItemStack);

            /** ItemStack item_id. */
            public item_id: number;

            /** ItemStack count. */
            public count: (number|Long);

            /**
             * Creates a new ItemStack instance using the specified properties.
             * @param [properties] Properties to set
             * @returns ItemStack instance
             */
            public static create(properties?: simplegoactor.client.IItemStack): simplegoactor.client.ItemStack;

            /**
             * Encodes the specified ItemStack message. Does not implicitly {@link simplegoactor.client.ItemStack.verify|verify} messages.
             * @param message ItemStack message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IItemStack, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified ItemStack message, length delimited. Does not implicitly {@link simplegoactor.client.ItemStack.verify|verify} messages.
             * @param message ItemStack message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IItemStack, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an ItemStack message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns ItemStack
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.ItemStack;

            /**
             * Decodes an ItemStack message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns ItemStack
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.ItemStack;

            /**
             * Verifies an ItemStack message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an ItemStack message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns ItemStack
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.ItemStack;

            /**
             * Creates a plain object from an ItemStack message. Also converts values to other types if specified.
             * @param message ItemStack
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.ItemStack, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this ItemStack to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for ItemStack
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a PlayerBrief. */
        interface IPlayerBrief {

            /** PlayerBrief player_id */
            player_id?: (number|Long|null);

            /** PlayerBrief account */
            account?: (string|null);

            /** PlayerBrief nickname */
            nickname?: (string|null);

            /** PlayerBrief home_sector_id */
            home_sector_id?: (number|null);

            /** PlayerBrief current_server_id */
            current_server_id?: (number|null);

            /** PlayerBrief alliance_id */
            alliance_id?: (number|Long|null);

            /** PlayerBrief alliance_tag */
            alliance_tag?: (string|null);

            /** PlayerBrief castle_level */
            castle_level?: (number|null);

            /** PlayerBrief power */
            power?: (number|Long|null);
        }

        /** Represents a PlayerBrief. */
        class PlayerBrief implements IPlayerBrief {

            /**
             * Constructs a new PlayerBrief.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IPlayerBrief);

            /** PlayerBrief player_id. */
            public player_id: (number|Long);

            /** PlayerBrief account. */
            public account: string;

            /** PlayerBrief nickname. */
            public nickname: string;

            /** PlayerBrief home_sector_id. */
            public home_sector_id: number;

            /** PlayerBrief current_server_id. */
            public current_server_id: number;

            /** PlayerBrief alliance_id. */
            public alliance_id: (number|Long);

            /** PlayerBrief alliance_tag. */
            public alliance_tag: string;

            /** PlayerBrief castle_level. */
            public castle_level: number;

            /** PlayerBrief power. */
            public power: (number|Long);

            /**
             * Creates a new PlayerBrief instance using the specified properties.
             * @param [properties] Properties to set
             * @returns PlayerBrief instance
             */
            public static create(properties?: simplegoactor.client.IPlayerBrief): simplegoactor.client.PlayerBrief;

            /**
             * Encodes the specified PlayerBrief message. Does not implicitly {@link simplegoactor.client.PlayerBrief.verify|verify} messages.
             * @param message PlayerBrief message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IPlayerBrief, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified PlayerBrief message, length delimited. Does not implicitly {@link simplegoactor.client.PlayerBrief.verify|verify} messages.
             * @param message PlayerBrief message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IPlayerBrief, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a PlayerBrief message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns PlayerBrief
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.PlayerBrief;

            /**
             * Decodes a PlayerBrief message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns PlayerBrief
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.PlayerBrief;

            /**
             * Verifies a PlayerBrief message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a PlayerBrief message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns PlayerBrief
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.PlayerBrief;

            /**
             * Creates a plain object from a PlayerBrief message. Also converts values to other types if specified.
             * @param message PlayerBrief
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.PlayerBrief, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this PlayerBrief to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for PlayerBrief
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SectorInfo. */
        interface ISectorInfo {

            /** SectorInfo sector_id */
            sector_id?: (number|null);

            /** SectorInfo name */
            name?: (string|null);

            /** SectorInfo status */
            status?: (number|null);

            /** SectorInfo allow_migrate_in */
            allow_migrate_in?: (boolean|null);

            /** SectorInfo registered_count */
            registered_count?: (number|null);
        }

        /** Represents a SectorInfo. */
        class SectorInfo implements ISectorInfo {

            /**
             * Constructs a new SectorInfo.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISectorInfo);

            /** SectorInfo sector_id. */
            public sector_id: number;

            /** SectorInfo name. */
            public name: string;

            /** SectorInfo status. */
            public status: number;

            /** SectorInfo allow_migrate_in. */
            public allow_migrate_in: boolean;

            /** SectorInfo registered_count. */
            public registered_count: number;

            /**
             * Creates a new SectorInfo instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SectorInfo instance
             */
            public static create(properties?: simplegoactor.client.ISectorInfo): simplegoactor.client.SectorInfo;

            /**
             * Encodes the specified SectorInfo message. Does not implicitly {@link simplegoactor.client.SectorInfo.verify|verify} messages.
             * @param message SectorInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISectorInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SectorInfo message, length delimited. Does not implicitly {@link simplegoactor.client.SectorInfo.verify|verify} messages.
             * @param message SectorInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISectorInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SectorInfo message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SectorInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SectorInfo;

            /**
             * Decodes a SectorInfo message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SectorInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SectorInfo;

            /**
             * Verifies a SectorInfo message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SectorInfo message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SectorInfo
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SectorInfo;

            /**
             * Creates a plain object from a SectorInfo message. Also converts values to other types if specified.
             * @param message SectorInfo
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SectorInfo, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SectorInfo to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SectorInfo
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a TilePos. */
        interface ITilePos {

            /** TilePos x */
            x?: (number|null);

            /** TilePos y */
            y?: (number|null);
        }

        /** Represents a TilePos. */
        class TilePos implements ITilePos {

            /**
             * Constructs a new TilePos.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ITilePos);

            /** TilePos x. */
            public x: number;

            /** TilePos y. */
            public y: number;

            /**
             * Creates a new TilePos instance using the specified properties.
             * @param [properties] Properties to set
             * @returns TilePos instance
             */
            public static create(properties?: simplegoactor.client.ITilePos): simplegoactor.client.TilePos;

            /**
             * Encodes the specified TilePos message. Does not implicitly {@link simplegoactor.client.TilePos.verify|verify} messages.
             * @param message TilePos message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ITilePos, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified TilePos message, length delimited. Does not implicitly {@link simplegoactor.client.TilePos.verify|verify} messages.
             * @param message TilePos message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ITilePos, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a TilePos message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns TilePos
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.TilePos;

            /**
             * Decodes a TilePos message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns TilePos
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.TilePos;

            /**
             * Verifies a TilePos message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a TilePos message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns TilePos
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.TilePos;

            /**
             * Creates a plain object from a TilePos message. Also converts values to other types if specified.
             * @param message TilePos
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.TilePos, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this TilePos to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for TilePos
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a HeartReq. */
        interface IHeartReq {

            /** HeartReq client_time */
            client_time?: (number|Long|null);
        }

        /** Represents a HeartReq. */
        class HeartReq implements IHeartReq {

            /**
             * Constructs a new HeartReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IHeartReq);

            /** HeartReq client_time. */
            public client_time: (number|Long);

            /**
             * Creates a new HeartReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns HeartReq instance
             */
            public static create(properties?: simplegoactor.client.IHeartReq): simplegoactor.client.HeartReq;

            /**
             * Encodes the specified HeartReq message. Does not implicitly {@link simplegoactor.client.HeartReq.verify|verify} messages.
             * @param message HeartReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IHeartReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified HeartReq message, length delimited. Does not implicitly {@link simplegoactor.client.HeartReq.verify|verify} messages.
             * @param message HeartReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IHeartReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a HeartReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns HeartReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.HeartReq;

            /**
             * Decodes a HeartReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns HeartReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.HeartReq;

            /**
             * Verifies a HeartReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a HeartReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns HeartReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.HeartReq;

            /**
             * Creates a plain object from a HeartReq message. Also converts values to other types if specified.
             * @param message HeartReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.HeartReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this HeartReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for HeartReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a HeartResp. */
        interface IHeartResp {

            /** HeartResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** HeartResp server_time */
            server_time?: (number|Long|null);
        }

        /** Represents a HeartResp. */
        class HeartResp implements IHeartResp {

            /**
             * Constructs a new HeartResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IHeartResp);

            /** HeartResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** HeartResp server_time. */
            public server_time: (number|Long);

            /**
             * Creates a new HeartResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns HeartResp instance
             */
            public static create(properties?: simplegoactor.client.IHeartResp): simplegoactor.client.HeartResp;

            /**
             * Encodes the specified HeartResp message. Does not implicitly {@link simplegoactor.client.HeartResp.verify|verify} messages.
             * @param message HeartResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IHeartResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified HeartResp message, length delimited. Does not implicitly {@link simplegoactor.client.HeartResp.verify|verify} messages.
             * @param message HeartResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IHeartResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a HeartResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns HeartResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.HeartResp;

            /**
             * Decodes a HeartResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns HeartResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.HeartResp;

            /**
             * Verifies a HeartResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a HeartResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns HeartResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.HeartResp;

            /**
             * Creates a plain object from a HeartResp message. Also converts values to other types if specified.
             * @param message HeartResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.HeartResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this HeartResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for HeartResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a PlayerLoginReq. */
        interface IPlayerLoginReq {

            /** PlayerLoginReq account */
            account?: (string|null);

            /** PlayerLoginReq home_sector_id */
            home_sector_id?: (number|null);

            /** PlayerLoginReq transfer_token */
            transfer_token?: (string|null);

            /** PlayerLoginReq nickname */
            nickname?: (string|null);
        }

        /** Represents a PlayerLoginReq. */
        class PlayerLoginReq implements IPlayerLoginReq {

            /**
             * Constructs a new PlayerLoginReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IPlayerLoginReq);

            /** PlayerLoginReq account. */
            public account: string;

            /** PlayerLoginReq home_sector_id. */
            public home_sector_id: number;

            /** PlayerLoginReq transfer_token. */
            public transfer_token: string;

            /** PlayerLoginReq nickname. */
            public nickname: string;

            /**
             * Creates a new PlayerLoginReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns PlayerLoginReq instance
             */
            public static create(properties?: simplegoactor.client.IPlayerLoginReq): simplegoactor.client.PlayerLoginReq;

            /**
             * Encodes the specified PlayerLoginReq message. Does not implicitly {@link simplegoactor.client.PlayerLoginReq.verify|verify} messages.
             * @param message PlayerLoginReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IPlayerLoginReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified PlayerLoginReq message, length delimited. Does not implicitly {@link simplegoactor.client.PlayerLoginReq.verify|verify} messages.
             * @param message PlayerLoginReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IPlayerLoginReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a PlayerLoginReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns PlayerLoginReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.PlayerLoginReq;

            /**
             * Decodes a PlayerLoginReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns PlayerLoginReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.PlayerLoginReq;

            /**
             * Verifies a PlayerLoginReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a PlayerLoginReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns PlayerLoginReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.PlayerLoginReq;

            /**
             * Creates a plain object from a PlayerLoginReq message. Also converts values to other types if specified.
             * @param message PlayerLoginReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.PlayerLoginReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this PlayerLoginReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for PlayerLoginReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a PlayerLoginResp. */
        interface IPlayerLoginResp {

            /** PlayerLoginResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** PlayerLoginResp brief */
            brief?: (simplegoactor.client.IPlayerBrief|null);

            /** PlayerLoginResp current_server_id */
            current_server_id?: (number|null);

            /** PlayerLoginResp is_kvk_server */
            is_kvk_server?: (boolean|null);

            /** PlayerLoginResp server_time_ms */
            server_time_ms?: (number|Long|null);
        }

        /** Represents a PlayerLoginResp. */
        class PlayerLoginResp implements IPlayerLoginResp {

            /**
             * Constructs a new PlayerLoginResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IPlayerLoginResp);

            /** PlayerLoginResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** PlayerLoginResp brief. */
            public brief?: (simplegoactor.client.IPlayerBrief|null);

            /** PlayerLoginResp current_server_id. */
            public current_server_id: number;

            /** PlayerLoginResp is_kvk_server. */
            public is_kvk_server: boolean;

            /** PlayerLoginResp server_time_ms. */
            public server_time_ms: (number|Long);

            /**
             * Creates a new PlayerLoginResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns PlayerLoginResp instance
             */
            public static create(properties?: simplegoactor.client.IPlayerLoginResp): simplegoactor.client.PlayerLoginResp;

            /**
             * Encodes the specified PlayerLoginResp message. Does not implicitly {@link simplegoactor.client.PlayerLoginResp.verify|verify} messages.
             * @param message PlayerLoginResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IPlayerLoginResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified PlayerLoginResp message, length delimited. Does not implicitly {@link simplegoactor.client.PlayerLoginResp.verify|verify} messages.
             * @param message PlayerLoginResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IPlayerLoginResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a PlayerLoginResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns PlayerLoginResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.PlayerLoginResp;

            /**
             * Decodes a PlayerLoginResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns PlayerLoginResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.PlayerLoginResp;

            /**
             * Verifies a PlayerLoginResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a PlayerLoginResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns PlayerLoginResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.PlayerLoginResp;

            /**
             * Creates a plain object from a PlayerLoginResp message. Also converts values to other types if specified.
             * @param message PlayerLoginResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.PlayerLoginResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this PlayerLoginResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for PlayerLoginResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a PlayerInfoPush. */
        interface IPlayerInfoPush {

            /** PlayerInfoPush brief */
            brief?: (simplegoactor.client.IPlayerBrief|null);

            /** PlayerInfoPush server_time_ms */
            server_time_ms?: (number|Long|null);
        }

        /** Represents a PlayerInfoPush. */
        class PlayerInfoPush implements IPlayerInfoPush {

            /**
             * Constructs a new PlayerInfoPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IPlayerInfoPush);

            /** PlayerInfoPush brief. */
            public brief?: (simplegoactor.client.IPlayerBrief|null);

            /** PlayerInfoPush server_time_ms. */
            public server_time_ms: (number|Long);

            /**
             * Creates a new PlayerInfoPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns PlayerInfoPush instance
             */
            public static create(properties?: simplegoactor.client.IPlayerInfoPush): simplegoactor.client.PlayerInfoPush;

            /**
             * Encodes the specified PlayerInfoPush message. Does not implicitly {@link simplegoactor.client.PlayerInfoPush.verify|verify} messages.
             * @param message PlayerInfoPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IPlayerInfoPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified PlayerInfoPush message, length delimited. Does not implicitly {@link simplegoactor.client.PlayerInfoPush.verify|verify} messages.
             * @param message PlayerInfoPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IPlayerInfoPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a PlayerInfoPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns PlayerInfoPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.PlayerInfoPush;

            /**
             * Decodes a PlayerInfoPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns PlayerInfoPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.PlayerInfoPush;

            /**
             * Verifies a PlayerInfoPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a PlayerInfoPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns PlayerInfoPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.PlayerInfoPush;

            /**
             * Creates a plain object from a PlayerInfoPush message. Also converts values to other types if specified.
             * @param message PlayerInfoPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.PlayerInfoPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this PlayerInfoPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for PlayerInfoPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AccountKickedPush. */
        interface IAccountKickedPush {

            /** AccountKickedPush reason */
            reason?: (simplegoactor.client.LogoutReason|null);

            /** AccountKickedPush message */
            message?: (string|null);
        }

        /** Represents an AccountKickedPush. */
        class AccountKickedPush implements IAccountKickedPush {

            /**
             * Constructs a new AccountKickedPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAccountKickedPush);

            /** AccountKickedPush reason. */
            public reason: simplegoactor.client.LogoutReason;

            /** AccountKickedPush message. */
            public message: string;

            /**
             * Creates a new AccountKickedPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AccountKickedPush instance
             */
            public static create(properties?: simplegoactor.client.IAccountKickedPush): simplegoactor.client.AccountKickedPush;

            /**
             * Encodes the specified AccountKickedPush message. Does not implicitly {@link simplegoactor.client.AccountKickedPush.verify|verify} messages.
             * @param message AccountKickedPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAccountKickedPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AccountKickedPush message, length delimited. Does not implicitly {@link simplegoactor.client.AccountKickedPush.verify|verify} messages.
             * @param message AccountKickedPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAccountKickedPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AccountKickedPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AccountKickedPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AccountKickedPush;

            /**
             * Decodes an AccountKickedPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AccountKickedPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AccountKickedPush;

            /**
             * Verifies an AccountKickedPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AccountKickedPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AccountKickedPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AccountKickedPush;

            /**
             * Creates a plain object from an AccountKickedPush message. Also converts values to other types if specified.
             * @param message AccountKickedPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AccountKickedPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AccountKickedPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AccountKickedPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgServerRedirectPush. */
        interface ISlgServerRedirectPush {

            /** SlgServerRedirectPush reason */
            reason?: (simplegoactor.client.RedirectReason|null);

            /** SlgServerRedirectPush from_server_id */
            from_server_id?: (number|null);

            /** SlgServerRedirectPush target_server_id */
            target_server_id?: (number|null);

            /** SlgServerRedirectPush target_ws_url */
            target_ws_url?: (string|null);

            /** SlgServerRedirectPush transfer_token */
            transfer_token?: (string|null);

            /** SlgServerRedirectPush new_x */
            new_x?: (number|null);

            /** SlgServerRedirectPush new_y */
            new_y?: (number|null);

            /** SlgServerRedirectPush notice */
            notice?: (string|null);
        }

        /** Represents a SlgServerRedirectPush. */
        class SlgServerRedirectPush implements ISlgServerRedirectPush {

            /**
             * Constructs a new SlgServerRedirectPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgServerRedirectPush);

            /** SlgServerRedirectPush reason. */
            public reason: simplegoactor.client.RedirectReason;

            /** SlgServerRedirectPush from_server_id. */
            public from_server_id: number;

            /** SlgServerRedirectPush target_server_id. */
            public target_server_id: number;

            /** SlgServerRedirectPush target_ws_url. */
            public target_ws_url: string;

            /** SlgServerRedirectPush transfer_token. */
            public transfer_token: string;

            /** SlgServerRedirectPush new_x. */
            public new_x: number;

            /** SlgServerRedirectPush new_y. */
            public new_y: number;

            /** SlgServerRedirectPush notice. */
            public notice: string;

            /**
             * Creates a new SlgServerRedirectPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgServerRedirectPush instance
             */
            public static create(properties?: simplegoactor.client.ISlgServerRedirectPush): simplegoactor.client.SlgServerRedirectPush;

            /**
             * Encodes the specified SlgServerRedirectPush message. Does not implicitly {@link simplegoactor.client.SlgServerRedirectPush.verify|verify} messages.
             * @param message SlgServerRedirectPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgServerRedirectPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgServerRedirectPush message, length delimited. Does not implicitly {@link simplegoactor.client.SlgServerRedirectPush.verify|verify} messages.
             * @param message SlgServerRedirectPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgServerRedirectPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgServerRedirectPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgServerRedirectPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgServerRedirectPush;

            /**
             * Decodes a SlgServerRedirectPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgServerRedirectPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgServerRedirectPush;

            /**
             * Verifies a SlgServerRedirectPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgServerRedirectPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgServerRedirectPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgServerRedirectPush;

            /**
             * Creates a plain object from a SlgServerRedirectPush message. Also converts values to other types if specified.
             * @param message SlgServerRedirectPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgServerRedirectPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgServerRedirectPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgServerRedirectPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a ClockSyncPush. */
        interface IClockSyncPush {

            /** ClockSyncPush server_time_ms */
            server_time_ms?: (number|Long|null);

            /** ClockSyncPush offset_ms */
            offset_ms?: (number|Long|null);
        }

        /** Represents a ClockSyncPush. */
        class ClockSyncPush implements IClockSyncPush {

            /**
             * Constructs a new ClockSyncPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IClockSyncPush);

            /** ClockSyncPush server_time_ms. */
            public server_time_ms: (number|Long);

            /** ClockSyncPush offset_ms. */
            public offset_ms: (number|Long);

            /**
             * Creates a new ClockSyncPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns ClockSyncPush instance
             */
            public static create(properties?: simplegoactor.client.IClockSyncPush): simplegoactor.client.ClockSyncPush;

            /**
             * Encodes the specified ClockSyncPush message. Does not implicitly {@link simplegoactor.client.ClockSyncPush.verify|verify} messages.
             * @param message ClockSyncPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IClockSyncPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified ClockSyncPush message, length delimited. Does not implicitly {@link simplegoactor.client.ClockSyncPush.verify|verify} messages.
             * @param message ClockSyncPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IClockSyncPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a ClockSyncPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns ClockSyncPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.ClockSyncPush;

            /**
             * Decodes a ClockSyncPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns ClockSyncPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.ClockSyncPush;

            /**
             * Verifies a ClockSyncPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a ClockSyncPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns ClockSyncPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.ClockSyncPush;

            /**
             * Creates a plain object from a ClockSyncPush message. Also converts values to other types if specified.
             * @param message ClockSyncPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.ClockSyncPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this ClockSyncPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for ClockSyncPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** LogoutReason enum. */
        enum LogoutReason {
            LOGOUT_REASON_NONE = 0,
            LOGOUT_OTHER_LOGIN = 1,
            LOGOUT_SERVER_SHUTDOWN = 2,
            LOGOUT_HEARTBEAT_TIMEOUT = 3,
            LOGOUT_SERVER_TRANSFER = 4
        }

        /** RedirectReason enum. */
        enum RedirectReason {
            REDIRECT_REASON_NONE = 0,
            REDIRECT_MIGRATE = 1,
            REDIRECT_KVK_ENTER = 2,
            REDIRECT_KVK_EXIT = 3
        }

        /** Properties of a BagInfoReq. */
        interface IBagInfoReq {
        }

        /** Represents a BagInfoReq. */
        class BagInfoReq implements IBagInfoReq {

            /**
             * Constructs a new BagInfoReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IBagInfoReq);

            /**
             * Creates a new BagInfoReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns BagInfoReq instance
             */
            public static create(properties?: simplegoactor.client.IBagInfoReq): simplegoactor.client.BagInfoReq;

            /**
             * Encodes the specified BagInfoReq message. Does not implicitly {@link simplegoactor.client.BagInfoReq.verify|verify} messages.
             * @param message BagInfoReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IBagInfoReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified BagInfoReq message, length delimited. Does not implicitly {@link simplegoactor.client.BagInfoReq.verify|verify} messages.
             * @param message BagInfoReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IBagInfoReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a BagInfoReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns BagInfoReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.BagInfoReq;

            /**
             * Decodes a BagInfoReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns BagInfoReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.BagInfoReq;

            /**
             * Verifies a BagInfoReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a BagInfoReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns BagInfoReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.BagInfoReq;

            /**
             * Creates a plain object from a BagInfoReq message. Also converts values to other types if specified.
             * @param message BagInfoReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.BagInfoReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this BagInfoReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for BagInfoReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a BagInfoResp. */
        interface IBagInfoResp {

            /** BagInfoResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** BagInfoResp items */
            items?: (simplegoactor.client.IItemStack[]|null);
        }

        /** Represents a BagInfoResp. */
        class BagInfoResp implements IBagInfoResp {

            /**
             * Constructs a new BagInfoResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IBagInfoResp);

            /** BagInfoResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** BagInfoResp items. */
            public items: simplegoactor.client.IItemStack[];

            /**
             * Creates a new BagInfoResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns BagInfoResp instance
             */
            public static create(properties?: simplegoactor.client.IBagInfoResp): simplegoactor.client.BagInfoResp;

            /**
             * Encodes the specified BagInfoResp message. Does not implicitly {@link simplegoactor.client.BagInfoResp.verify|verify} messages.
             * @param message BagInfoResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IBagInfoResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified BagInfoResp message, length delimited. Does not implicitly {@link simplegoactor.client.BagInfoResp.verify|verify} messages.
             * @param message BagInfoResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IBagInfoResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a BagInfoResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns BagInfoResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.BagInfoResp;

            /**
             * Decodes a BagInfoResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns BagInfoResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.BagInfoResp;

            /**
             * Verifies a BagInfoResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a BagInfoResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns BagInfoResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.BagInfoResp;

            /**
             * Creates a plain object from a BagInfoResp message. Also converts values to other types if specified.
             * @param message BagInfoResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.BagInfoResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this BagInfoResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for BagInfoResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an ItemUseReq. */
        interface IItemUseReq {

            /** ItemUseReq item_id */
            item_id?: (number|null);

            /** ItemUseReq count */
            count?: (number|null);
        }

        /** Represents an ItemUseReq. */
        class ItemUseReq implements IItemUseReq {

            /**
             * Constructs a new ItemUseReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IItemUseReq);

            /** ItemUseReq item_id. */
            public item_id: number;

            /** ItemUseReq count. */
            public count: number;

            /**
             * Creates a new ItemUseReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns ItemUseReq instance
             */
            public static create(properties?: simplegoactor.client.IItemUseReq): simplegoactor.client.ItemUseReq;

            /**
             * Encodes the specified ItemUseReq message. Does not implicitly {@link simplegoactor.client.ItemUseReq.verify|verify} messages.
             * @param message ItemUseReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IItemUseReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified ItemUseReq message, length delimited. Does not implicitly {@link simplegoactor.client.ItemUseReq.verify|verify} messages.
             * @param message ItemUseReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IItemUseReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an ItemUseReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns ItemUseReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.ItemUseReq;

            /**
             * Decodes an ItemUseReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns ItemUseReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.ItemUseReq;

            /**
             * Verifies an ItemUseReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an ItemUseReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns ItemUseReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.ItemUseReq;

            /**
             * Creates a plain object from an ItemUseReq message. Also converts values to other types if specified.
             * @param message ItemUseReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.ItemUseReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this ItemUseReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for ItemUseReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an ItemUseResp. */
        interface IItemUseResp {

            /** ItemUseResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** ItemUseResp changed_items */
            changed_items?: (simplegoactor.client.IItemStack[]|null);

            /** ItemUseResp stamina */
            stamina?: (number|null);

            /** ItemUseResp shield_end_ms */
            shield_end_ms?: (number|Long|null);
        }

        /** Represents an ItemUseResp. */
        class ItemUseResp implements IItemUseResp {

            /**
             * Constructs a new ItemUseResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IItemUseResp);

            /** ItemUseResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** ItemUseResp changed_items. */
            public changed_items: simplegoactor.client.IItemStack[];

            /** ItemUseResp stamina. */
            public stamina: number;

            /** ItemUseResp shield_end_ms. */
            public shield_end_ms: (number|Long);

            /**
             * Creates a new ItemUseResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns ItemUseResp instance
             */
            public static create(properties?: simplegoactor.client.IItemUseResp): simplegoactor.client.ItemUseResp;

            /**
             * Encodes the specified ItemUseResp message. Does not implicitly {@link simplegoactor.client.ItemUseResp.verify|verify} messages.
             * @param message ItemUseResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IItemUseResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified ItemUseResp message, length delimited. Does not implicitly {@link simplegoactor.client.ItemUseResp.verify|verify} messages.
             * @param message ItemUseResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IItemUseResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an ItemUseResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns ItemUseResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.ItemUseResp;

            /**
             * Decodes an ItemUseResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns ItemUseResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.ItemUseResp;

            /**
             * Verifies an ItemUseResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an ItemUseResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns ItemUseResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.ItemUseResp;

            /**
             * Creates a plain object from an ItemUseResp message. Also converts values to other types if specified.
             * @param message ItemUseResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.ItemUseResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this ItemUseResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for ItemUseResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a BagUpdatePush. */
        interface IBagUpdatePush {

            /** BagUpdatePush changed_items */
            changed_items?: (simplegoactor.client.IItemStack[]|null);
        }

        /** Represents a BagUpdatePush. */
        class BagUpdatePush implements IBagUpdatePush {

            /**
             * Constructs a new BagUpdatePush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IBagUpdatePush);

            /** BagUpdatePush changed_items. */
            public changed_items: simplegoactor.client.IItemStack[];

            /**
             * Creates a new BagUpdatePush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns BagUpdatePush instance
             */
            public static create(properties?: simplegoactor.client.IBagUpdatePush): simplegoactor.client.BagUpdatePush;

            /**
             * Encodes the specified BagUpdatePush message. Does not implicitly {@link simplegoactor.client.BagUpdatePush.verify|verify} messages.
             * @param message BagUpdatePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IBagUpdatePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified BagUpdatePush message, length delimited. Does not implicitly {@link simplegoactor.client.BagUpdatePush.verify|verify} messages.
             * @param message BagUpdatePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IBagUpdatePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a BagUpdatePush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns BagUpdatePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.BagUpdatePush;

            /**
             * Decodes a BagUpdatePush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns BagUpdatePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.BagUpdatePush;

            /**
             * Verifies a BagUpdatePush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a BagUpdatePush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns BagUpdatePush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.BagUpdatePush;

            /**
             * Creates a plain object from a BagUpdatePush message. Also converts values to other types if specified.
             * @param message BagUpdatePush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.BagUpdatePush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this BagUpdatePush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for BagUpdatePush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgCityInfoReq. */
        interface ISlgCityInfoReq {
        }

        /** Represents a SlgCityInfoReq. */
        class SlgCityInfoReq implements ISlgCityInfoReq {

            /**
             * Constructs a new SlgCityInfoReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgCityInfoReq);

            /**
             * Creates a new SlgCityInfoReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgCityInfoReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgCityInfoReq): simplegoactor.client.SlgCityInfoReq;

            /**
             * Encodes the specified SlgCityInfoReq message. Does not implicitly {@link simplegoactor.client.SlgCityInfoReq.verify|verify} messages.
             * @param message SlgCityInfoReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgCityInfoReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgCityInfoReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgCityInfoReq.verify|verify} messages.
             * @param message SlgCityInfoReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgCityInfoReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgCityInfoReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgCityInfoReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgCityInfoReq;

            /**
             * Decodes a SlgCityInfoReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgCityInfoReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgCityInfoReq;

            /**
             * Verifies a SlgCityInfoReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgCityInfoReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgCityInfoReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgCityInfoReq;

            /**
             * Creates a plain object from a SlgCityInfoReq message. Also converts values to other types if specified.
             * @param message SlgCityInfoReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgCityInfoReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgCityInfoReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgCityInfoReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgCityInfoResp. */
        interface ISlgCityInfoResp {

            /** SlgCityInfoResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgCityInfoResp city */
            city?: (simplegoactor.client.ISlgCitySnapshot|null);
        }

        /** Represents a SlgCityInfoResp. */
        class SlgCityInfoResp implements ISlgCityInfoResp {

            /**
             * Constructs a new SlgCityInfoResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgCityInfoResp);

            /** SlgCityInfoResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgCityInfoResp city. */
            public city?: (simplegoactor.client.ISlgCitySnapshot|null);

            /**
             * Creates a new SlgCityInfoResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgCityInfoResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgCityInfoResp): simplegoactor.client.SlgCityInfoResp;

            /**
             * Encodes the specified SlgCityInfoResp message. Does not implicitly {@link simplegoactor.client.SlgCityInfoResp.verify|verify} messages.
             * @param message SlgCityInfoResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgCityInfoResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgCityInfoResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgCityInfoResp.verify|verify} messages.
             * @param message SlgCityInfoResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgCityInfoResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgCityInfoResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgCityInfoResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgCityInfoResp;

            /**
             * Decodes a SlgCityInfoResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgCityInfoResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgCityInfoResp;

            /**
             * Verifies a SlgCityInfoResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgCityInfoResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgCityInfoResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgCityInfoResp;

            /**
             * Creates a plain object from a SlgCityInfoResp message. Also converts values to other types if specified.
             * @param message SlgCityInfoResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgCityInfoResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgCityInfoResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgCityInfoResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgResourceCollectReq. */
        interface ISlgResourceCollectReq {

            /** SlgResourceCollectReq building_type */
            building_type?: (number|null);
        }

        /** Represents a SlgResourceCollectReq. */
        class SlgResourceCollectReq implements ISlgResourceCollectReq {

            /**
             * Constructs a new SlgResourceCollectReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgResourceCollectReq);

            /** SlgResourceCollectReq building_type. */
            public building_type: number;

            /**
             * Creates a new SlgResourceCollectReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgResourceCollectReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgResourceCollectReq): simplegoactor.client.SlgResourceCollectReq;

            /**
             * Encodes the specified SlgResourceCollectReq message. Does not implicitly {@link simplegoactor.client.SlgResourceCollectReq.verify|verify} messages.
             * @param message SlgResourceCollectReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgResourceCollectReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgResourceCollectReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgResourceCollectReq.verify|verify} messages.
             * @param message SlgResourceCollectReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgResourceCollectReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgResourceCollectReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgResourceCollectReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgResourceCollectReq;

            /**
             * Decodes a SlgResourceCollectReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgResourceCollectReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgResourceCollectReq;

            /**
             * Verifies a SlgResourceCollectReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgResourceCollectReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgResourceCollectReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgResourceCollectReq;

            /**
             * Creates a plain object from a SlgResourceCollectReq message. Also converts values to other types if specified.
             * @param message SlgResourceCollectReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgResourceCollectReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgResourceCollectReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgResourceCollectReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgResourceCollectResp. */
        interface ISlgResourceCollectResp {

            /** SlgResourceCollectResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgResourceCollectResp gained_food */
            gained_food?: (number|Long|null);

            /** SlgResourceCollectResp gained_wood */
            gained_wood?: (number|Long|null);

            /** SlgResourceCollectResp gained_stone */
            gained_stone?: (number|Long|null);

            /** SlgResourceCollectResp gained_gold */
            gained_gold?: (number|Long|null);

            /** SlgResourceCollectResp city */
            city?: (simplegoactor.client.ISlgCitySnapshot|null);
        }

        /** Represents a SlgResourceCollectResp. */
        class SlgResourceCollectResp implements ISlgResourceCollectResp {

            /**
             * Constructs a new SlgResourceCollectResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgResourceCollectResp);

            /** SlgResourceCollectResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgResourceCollectResp gained_food. */
            public gained_food: (number|Long);

            /** SlgResourceCollectResp gained_wood. */
            public gained_wood: (number|Long);

            /** SlgResourceCollectResp gained_stone. */
            public gained_stone: (number|Long);

            /** SlgResourceCollectResp gained_gold. */
            public gained_gold: (number|Long);

            /** SlgResourceCollectResp city. */
            public city?: (simplegoactor.client.ISlgCitySnapshot|null);

            /**
             * Creates a new SlgResourceCollectResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgResourceCollectResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgResourceCollectResp): simplegoactor.client.SlgResourceCollectResp;

            /**
             * Encodes the specified SlgResourceCollectResp message. Does not implicitly {@link simplegoactor.client.SlgResourceCollectResp.verify|verify} messages.
             * @param message SlgResourceCollectResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgResourceCollectResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgResourceCollectResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgResourceCollectResp.verify|verify} messages.
             * @param message SlgResourceCollectResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgResourceCollectResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgResourceCollectResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgResourceCollectResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgResourceCollectResp;

            /**
             * Decodes a SlgResourceCollectResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgResourceCollectResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgResourceCollectResp;

            /**
             * Verifies a SlgResourceCollectResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgResourceCollectResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgResourceCollectResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgResourceCollectResp;

            /**
             * Creates a plain object from a SlgResourceCollectResp message. Also converts values to other types if specified.
             * @param message SlgResourceCollectResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgResourceCollectResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgResourceCollectResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgResourceCollectResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgBuildUpgradeReq. */
        interface ISlgBuildUpgradeReq {

            /** SlgBuildUpgradeReq building_type */
            building_type?: (number|null);
        }

        /** Represents a SlgBuildUpgradeReq. */
        class SlgBuildUpgradeReq implements ISlgBuildUpgradeReq {

            /**
             * Constructs a new SlgBuildUpgradeReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgBuildUpgradeReq);

            /** SlgBuildUpgradeReq building_type. */
            public building_type: number;

            /**
             * Creates a new SlgBuildUpgradeReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgBuildUpgradeReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgBuildUpgradeReq): simplegoactor.client.SlgBuildUpgradeReq;

            /**
             * Encodes the specified SlgBuildUpgradeReq message. Does not implicitly {@link simplegoactor.client.SlgBuildUpgradeReq.verify|verify} messages.
             * @param message SlgBuildUpgradeReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgBuildUpgradeReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgBuildUpgradeReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgBuildUpgradeReq.verify|verify} messages.
             * @param message SlgBuildUpgradeReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgBuildUpgradeReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgBuildUpgradeReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgBuildUpgradeReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgBuildUpgradeReq;

            /**
             * Decodes a SlgBuildUpgradeReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgBuildUpgradeReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgBuildUpgradeReq;

            /**
             * Verifies a SlgBuildUpgradeReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgBuildUpgradeReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgBuildUpgradeReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgBuildUpgradeReq;

            /**
             * Creates a plain object from a SlgBuildUpgradeReq message. Also converts values to other types if specified.
             * @param message SlgBuildUpgradeReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgBuildUpgradeReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgBuildUpgradeReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgBuildUpgradeReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgBuildUpgradeResp. */
        interface ISlgBuildUpgradeResp {

            /** SlgBuildUpgradeResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgBuildUpgradeResp queue */
            queue?: (simplegoactor.client.ISlgQueueInfo|null);

            /** SlgBuildUpgradeResp city */
            city?: (simplegoactor.client.ISlgCitySnapshot|null);
        }

        /** Represents a SlgBuildUpgradeResp. */
        class SlgBuildUpgradeResp implements ISlgBuildUpgradeResp {

            /**
             * Constructs a new SlgBuildUpgradeResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgBuildUpgradeResp);

            /** SlgBuildUpgradeResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgBuildUpgradeResp queue. */
            public queue?: (simplegoactor.client.ISlgQueueInfo|null);

            /** SlgBuildUpgradeResp city. */
            public city?: (simplegoactor.client.ISlgCitySnapshot|null);

            /**
             * Creates a new SlgBuildUpgradeResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgBuildUpgradeResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgBuildUpgradeResp): simplegoactor.client.SlgBuildUpgradeResp;

            /**
             * Encodes the specified SlgBuildUpgradeResp message. Does not implicitly {@link simplegoactor.client.SlgBuildUpgradeResp.verify|verify} messages.
             * @param message SlgBuildUpgradeResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgBuildUpgradeResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgBuildUpgradeResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgBuildUpgradeResp.verify|verify} messages.
             * @param message SlgBuildUpgradeResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgBuildUpgradeResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgBuildUpgradeResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgBuildUpgradeResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgBuildUpgradeResp;

            /**
             * Decodes a SlgBuildUpgradeResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgBuildUpgradeResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgBuildUpgradeResp;

            /**
             * Verifies a SlgBuildUpgradeResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgBuildUpgradeResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgBuildUpgradeResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgBuildUpgradeResp;

            /**
             * Creates a plain object from a SlgBuildUpgradeResp message. Also converts values to other types if specified.
             * @param message SlgBuildUpgradeResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgBuildUpgradeResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgBuildUpgradeResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgBuildUpgradeResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgQueueSpeedupReq. */
        interface ISlgQueueSpeedupReq {

            /** SlgQueueSpeedupReq queue_id */
            queue_id?: (string|null);

            /** SlgQueueSpeedupReq item_id */
            item_id?: (number|null);

            /** SlgQueueSpeedupReq count */
            count?: (number|null);
        }

        /** Represents a SlgQueueSpeedupReq. */
        class SlgQueueSpeedupReq implements ISlgQueueSpeedupReq {

            /**
             * Constructs a new SlgQueueSpeedupReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgQueueSpeedupReq);

            /** SlgQueueSpeedupReq queue_id. */
            public queue_id: string;

            /** SlgQueueSpeedupReq item_id. */
            public item_id: number;

            /** SlgQueueSpeedupReq count. */
            public count: number;

            /**
             * Creates a new SlgQueueSpeedupReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgQueueSpeedupReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgQueueSpeedupReq): simplegoactor.client.SlgQueueSpeedupReq;

            /**
             * Encodes the specified SlgQueueSpeedupReq message. Does not implicitly {@link simplegoactor.client.SlgQueueSpeedupReq.verify|verify} messages.
             * @param message SlgQueueSpeedupReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgQueueSpeedupReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgQueueSpeedupReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgQueueSpeedupReq.verify|verify} messages.
             * @param message SlgQueueSpeedupReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgQueueSpeedupReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgQueueSpeedupReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgQueueSpeedupReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgQueueSpeedupReq;

            /**
             * Decodes a SlgQueueSpeedupReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgQueueSpeedupReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgQueueSpeedupReq;

            /**
             * Verifies a SlgQueueSpeedupReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgQueueSpeedupReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgQueueSpeedupReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgQueueSpeedupReq;

            /**
             * Creates a plain object from a SlgQueueSpeedupReq message. Also converts values to other types if specified.
             * @param message SlgQueueSpeedupReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgQueueSpeedupReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgQueueSpeedupReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgQueueSpeedupReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgQueueSpeedupResp. */
        interface ISlgQueueSpeedupResp {

            /** SlgQueueSpeedupResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgQueueSpeedupResp finished */
            finished?: (boolean|null);

            /** SlgQueueSpeedupResp city */
            city?: (simplegoactor.client.ISlgCitySnapshot|null);
        }

        /** Represents a SlgQueueSpeedupResp. */
        class SlgQueueSpeedupResp implements ISlgQueueSpeedupResp {

            /**
             * Constructs a new SlgQueueSpeedupResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgQueueSpeedupResp);

            /** SlgQueueSpeedupResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgQueueSpeedupResp finished. */
            public finished: boolean;

            /** SlgQueueSpeedupResp city. */
            public city?: (simplegoactor.client.ISlgCitySnapshot|null);

            /**
             * Creates a new SlgQueueSpeedupResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgQueueSpeedupResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgQueueSpeedupResp): simplegoactor.client.SlgQueueSpeedupResp;

            /**
             * Encodes the specified SlgQueueSpeedupResp message. Does not implicitly {@link simplegoactor.client.SlgQueueSpeedupResp.verify|verify} messages.
             * @param message SlgQueueSpeedupResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgQueueSpeedupResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgQueueSpeedupResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgQueueSpeedupResp.verify|verify} messages.
             * @param message SlgQueueSpeedupResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgQueueSpeedupResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgQueueSpeedupResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgQueueSpeedupResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgQueueSpeedupResp;

            /**
             * Decodes a SlgQueueSpeedupResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgQueueSpeedupResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgQueueSpeedupResp;

            /**
             * Verifies a SlgQueueSpeedupResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgQueueSpeedupResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgQueueSpeedupResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgQueueSpeedupResp;

            /**
             * Creates a plain object from a SlgQueueSpeedupResp message. Also converts values to other types if specified.
             * @param message SlgQueueSpeedupResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgQueueSpeedupResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgQueueSpeedupResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgQueueSpeedupResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgTechResearchReq. */
        interface ISlgTechResearchReq {

            /** SlgTechResearchReq tech_id */
            tech_id?: (number|null);
        }

        /** Represents a SlgTechResearchReq. */
        class SlgTechResearchReq implements ISlgTechResearchReq {

            /**
             * Constructs a new SlgTechResearchReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgTechResearchReq);

            /** SlgTechResearchReq tech_id. */
            public tech_id: number;

            /**
             * Creates a new SlgTechResearchReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgTechResearchReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgTechResearchReq): simplegoactor.client.SlgTechResearchReq;

            /**
             * Encodes the specified SlgTechResearchReq message. Does not implicitly {@link simplegoactor.client.SlgTechResearchReq.verify|verify} messages.
             * @param message SlgTechResearchReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgTechResearchReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgTechResearchReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgTechResearchReq.verify|verify} messages.
             * @param message SlgTechResearchReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgTechResearchReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgTechResearchReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgTechResearchReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgTechResearchReq;

            /**
             * Decodes a SlgTechResearchReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgTechResearchReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgTechResearchReq;

            /**
             * Verifies a SlgTechResearchReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgTechResearchReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgTechResearchReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgTechResearchReq;

            /**
             * Creates a plain object from a SlgTechResearchReq message. Also converts values to other types if specified.
             * @param message SlgTechResearchReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgTechResearchReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgTechResearchReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgTechResearchReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgTechResearchResp. */
        interface ISlgTechResearchResp {

            /** SlgTechResearchResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgTechResearchResp queue */
            queue?: (simplegoactor.client.ISlgQueueInfo|null);

            /** SlgTechResearchResp city */
            city?: (simplegoactor.client.ISlgCitySnapshot|null);
        }

        /** Represents a SlgTechResearchResp. */
        class SlgTechResearchResp implements ISlgTechResearchResp {

            /**
             * Constructs a new SlgTechResearchResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgTechResearchResp);

            /** SlgTechResearchResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgTechResearchResp queue. */
            public queue?: (simplegoactor.client.ISlgQueueInfo|null);

            /** SlgTechResearchResp city. */
            public city?: (simplegoactor.client.ISlgCitySnapshot|null);

            /**
             * Creates a new SlgTechResearchResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgTechResearchResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgTechResearchResp): simplegoactor.client.SlgTechResearchResp;

            /**
             * Encodes the specified SlgTechResearchResp message. Does not implicitly {@link simplegoactor.client.SlgTechResearchResp.verify|verify} messages.
             * @param message SlgTechResearchResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgTechResearchResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgTechResearchResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgTechResearchResp.verify|verify} messages.
             * @param message SlgTechResearchResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgTechResearchResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgTechResearchResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgTechResearchResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgTechResearchResp;

            /**
             * Decodes a SlgTechResearchResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgTechResearchResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgTechResearchResp;

            /**
             * Verifies a SlgTechResearchResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgTechResearchResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgTechResearchResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgTechResearchResp;

            /**
             * Creates a plain object from a SlgTechResearchResp message. Also converts values to other types if specified.
             * @param message SlgTechResearchResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgTechResearchResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgTechResearchResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgTechResearchResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgTrainTroopReq. */
        interface ISlgTrainTroopReq {

            /** SlgTrainTroopReq unit_id */
            unit_id?: (number|null);

            /** SlgTrainTroopReq count */
            count?: (number|null);
        }

        /** Represents a SlgTrainTroopReq. */
        class SlgTrainTroopReq implements ISlgTrainTroopReq {

            /**
             * Constructs a new SlgTrainTroopReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgTrainTroopReq);

            /** SlgTrainTroopReq unit_id. */
            public unit_id: number;

            /** SlgTrainTroopReq count. */
            public count: number;

            /**
             * Creates a new SlgTrainTroopReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgTrainTroopReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgTrainTroopReq): simplegoactor.client.SlgTrainTroopReq;

            /**
             * Encodes the specified SlgTrainTroopReq message. Does not implicitly {@link simplegoactor.client.SlgTrainTroopReq.verify|verify} messages.
             * @param message SlgTrainTroopReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgTrainTroopReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgTrainTroopReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgTrainTroopReq.verify|verify} messages.
             * @param message SlgTrainTroopReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgTrainTroopReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgTrainTroopReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgTrainTroopReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgTrainTroopReq;

            /**
             * Decodes a SlgTrainTroopReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgTrainTroopReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgTrainTroopReq;

            /**
             * Verifies a SlgTrainTroopReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgTrainTroopReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgTrainTroopReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgTrainTroopReq;

            /**
             * Creates a plain object from a SlgTrainTroopReq message. Also converts values to other types if specified.
             * @param message SlgTrainTroopReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgTrainTroopReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgTrainTroopReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgTrainTroopReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgTrainTroopResp. */
        interface ISlgTrainTroopResp {

            /** SlgTrainTroopResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgTrainTroopResp queue */
            queue?: (simplegoactor.client.ISlgQueueInfo|null);

            /** SlgTrainTroopResp city */
            city?: (simplegoactor.client.ISlgCitySnapshot|null);
        }

        /** Represents a SlgTrainTroopResp. */
        class SlgTrainTroopResp implements ISlgTrainTroopResp {

            /**
             * Constructs a new SlgTrainTroopResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgTrainTroopResp);

            /** SlgTrainTroopResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgTrainTroopResp queue. */
            public queue?: (simplegoactor.client.ISlgQueueInfo|null);

            /** SlgTrainTroopResp city. */
            public city?: (simplegoactor.client.ISlgCitySnapshot|null);

            /**
             * Creates a new SlgTrainTroopResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgTrainTroopResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgTrainTroopResp): simplegoactor.client.SlgTrainTroopResp;

            /**
             * Encodes the specified SlgTrainTroopResp message. Does not implicitly {@link simplegoactor.client.SlgTrainTroopResp.verify|verify} messages.
             * @param message SlgTrainTroopResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgTrainTroopResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgTrainTroopResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgTrainTroopResp.verify|verify} messages.
             * @param message SlgTrainTroopResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgTrainTroopResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgTrainTroopResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgTrainTroopResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgTrainTroopResp;

            /**
             * Decodes a SlgTrainTroopResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgTrainTroopResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgTrainTroopResp;

            /**
             * Verifies a SlgTrainTroopResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgTrainTroopResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgTrainTroopResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgTrainTroopResp;

            /**
             * Creates a plain object from a SlgTrainTroopResp message. Also converts values to other types if specified.
             * @param message SlgTrainTroopResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgTrainTroopResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgTrainTroopResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgTrainTroopResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgHealWoundedReq. */
        interface ISlgHealWoundedReq {

            /** SlgHealWoundedReq unit_id_2_count_map */
            unit_id_2_count_map?: ({ [k: string]: number }|null);
        }

        /** Represents a SlgHealWoundedReq. */
        class SlgHealWoundedReq implements ISlgHealWoundedReq {

            /**
             * Constructs a new SlgHealWoundedReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgHealWoundedReq);

            /** SlgHealWoundedReq unit_id_2_count_map. */
            public unit_id_2_count_map: { [k: string]: number };

            /**
             * Creates a new SlgHealWoundedReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgHealWoundedReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgHealWoundedReq): simplegoactor.client.SlgHealWoundedReq;

            /**
             * Encodes the specified SlgHealWoundedReq message. Does not implicitly {@link simplegoactor.client.SlgHealWoundedReq.verify|verify} messages.
             * @param message SlgHealWoundedReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgHealWoundedReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgHealWoundedReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgHealWoundedReq.verify|verify} messages.
             * @param message SlgHealWoundedReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgHealWoundedReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgHealWoundedReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgHealWoundedReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgHealWoundedReq;

            /**
             * Decodes a SlgHealWoundedReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgHealWoundedReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgHealWoundedReq;

            /**
             * Verifies a SlgHealWoundedReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgHealWoundedReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgHealWoundedReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgHealWoundedReq;

            /**
             * Creates a plain object from a SlgHealWoundedReq message. Also converts values to other types if specified.
             * @param message SlgHealWoundedReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgHealWoundedReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgHealWoundedReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgHealWoundedReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgHealWoundedResp. */
        interface ISlgHealWoundedResp {

            /** SlgHealWoundedResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgHealWoundedResp queue */
            queue?: (simplegoactor.client.ISlgQueueInfo|null);

            /** SlgHealWoundedResp city */
            city?: (simplegoactor.client.ISlgCitySnapshot|null);
        }

        /** Represents a SlgHealWoundedResp. */
        class SlgHealWoundedResp implements ISlgHealWoundedResp {

            /**
             * Constructs a new SlgHealWoundedResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgHealWoundedResp);

            /** SlgHealWoundedResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgHealWoundedResp queue. */
            public queue?: (simplegoactor.client.ISlgQueueInfo|null);

            /** SlgHealWoundedResp city. */
            public city?: (simplegoactor.client.ISlgCitySnapshot|null);

            /**
             * Creates a new SlgHealWoundedResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgHealWoundedResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgHealWoundedResp): simplegoactor.client.SlgHealWoundedResp;

            /**
             * Encodes the specified SlgHealWoundedResp message. Does not implicitly {@link simplegoactor.client.SlgHealWoundedResp.verify|verify} messages.
             * @param message SlgHealWoundedResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgHealWoundedResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgHealWoundedResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgHealWoundedResp.verify|verify} messages.
             * @param message SlgHealWoundedResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgHealWoundedResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgHealWoundedResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgHealWoundedResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgHealWoundedResp;

            /**
             * Decodes a SlgHealWoundedResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgHealWoundedResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgHealWoundedResp;

            /**
             * Verifies a SlgHealWoundedResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgHealWoundedResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgHealWoundedResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgHealWoundedResp;

            /**
             * Creates a plain object from a SlgHealWoundedResp message. Also converts values to other types if specified.
             * @param message SlgHealWoundedResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgHealWoundedResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgHealWoundedResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgHealWoundedResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgHeroRecruitReq. */
        interface ISlgHeroRecruitReq {

            /** SlgHeroRecruitReq hero_id */
            hero_id?: (number|null);
        }

        /** Represents a SlgHeroRecruitReq. */
        class SlgHeroRecruitReq implements ISlgHeroRecruitReq {

            /**
             * Constructs a new SlgHeroRecruitReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgHeroRecruitReq);

            /** SlgHeroRecruitReq hero_id. */
            public hero_id: number;

            /**
             * Creates a new SlgHeroRecruitReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgHeroRecruitReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgHeroRecruitReq): simplegoactor.client.SlgHeroRecruitReq;

            /**
             * Encodes the specified SlgHeroRecruitReq message. Does not implicitly {@link simplegoactor.client.SlgHeroRecruitReq.verify|verify} messages.
             * @param message SlgHeroRecruitReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgHeroRecruitReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgHeroRecruitReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgHeroRecruitReq.verify|verify} messages.
             * @param message SlgHeroRecruitReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgHeroRecruitReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgHeroRecruitReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgHeroRecruitReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgHeroRecruitReq;

            /**
             * Decodes a SlgHeroRecruitReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgHeroRecruitReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgHeroRecruitReq;

            /**
             * Verifies a SlgHeroRecruitReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgHeroRecruitReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgHeroRecruitReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgHeroRecruitReq;

            /**
             * Creates a plain object from a SlgHeroRecruitReq message. Also converts values to other types if specified.
             * @param message SlgHeroRecruitReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgHeroRecruitReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgHeroRecruitReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgHeroRecruitReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgHeroRecruitResp. */
        interface ISlgHeroRecruitResp {

            /** SlgHeroRecruitResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgHeroRecruitResp hero */
            hero?: (simplegoactor.client.ISlgHeroInfo|null);

            /** SlgHeroRecruitResp attrs */
            attrs?: (simplegoactor.client.ISlgAttrPanel|null);
        }

        /** Represents a SlgHeroRecruitResp. */
        class SlgHeroRecruitResp implements ISlgHeroRecruitResp {

            /**
             * Constructs a new SlgHeroRecruitResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgHeroRecruitResp);

            /** SlgHeroRecruitResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgHeroRecruitResp hero. */
            public hero?: (simplegoactor.client.ISlgHeroInfo|null);

            /** SlgHeroRecruitResp attrs. */
            public attrs?: (simplegoactor.client.ISlgAttrPanel|null);

            /**
             * Creates a new SlgHeroRecruitResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgHeroRecruitResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgHeroRecruitResp): simplegoactor.client.SlgHeroRecruitResp;

            /**
             * Encodes the specified SlgHeroRecruitResp message. Does not implicitly {@link simplegoactor.client.SlgHeroRecruitResp.verify|verify} messages.
             * @param message SlgHeroRecruitResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgHeroRecruitResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgHeroRecruitResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgHeroRecruitResp.verify|verify} messages.
             * @param message SlgHeroRecruitResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgHeroRecruitResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgHeroRecruitResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgHeroRecruitResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgHeroRecruitResp;

            /**
             * Decodes a SlgHeroRecruitResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgHeroRecruitResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgHeroRecruitResp;

            /**
             * Verifies a SlgHeroRecruitResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgHeroRecruitResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgHeroRecruitResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgHeroRecruitResp;

            /**
             * Creates a plain object from a SlgHeroRecruitResp message. Also converts values to other types if specified.
             * @param message SlgHeroRecruitResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgHeroRecruitResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgHeroRecruitResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgHeroRecruitResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgHeroUpgradeReq. */
        interface ISlgHeroUpgradeReq {

            /** SlgHeroUpgradeReq hero_id */
            hero_id?: (number|null);

            /** SlgHeroUpgradeReq book_count */
            book_count?: (number|null);
        }

        /** Represents a SlgHeroUpgradeReq. */
        class SlgHeroUpgradeReq implements ISlgHeroUpgradeReq {

            /**
             * Constructs a new SlgHeroUpgradeReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgHeroUpgradeReq);

            /** SlgHeroUpgradeReq hero_id. */
            public hero_id: number;

            /** SlgHeroUpgradeReq book_count. */
            public book_count: number;

            /**
             * Creates a new SlgHeroUpgradeReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgHeroUpgradeReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgHeroUpgradeReq): simplegoactor.client.SlgHeroUpgradeReq;

            /**
             * Encodes the specified SlgHeroUpgradeReq message. Does not implicitly {@link simplegoactor.client.SlgHeroUpgradeReq.verify|verify} messages.
             * @param message SlgHeroUpgradeReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgHeroUpgradeReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgHeroUpgradeReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgHeroUpgradeReq.verify|verify} messages.
             * @param message SlgHeroUpgradeReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgHeroUpgradeReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgHeroUpgradeReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgHeroUpgradeReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgHeroUpgradeReq;

            /**
             * Decodes a SlgHeroUpgradeReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgHeroUpgradeReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgHeroUpgradeReq;

            /**
             * Verifies a SlgHeroUpgradeReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgHeroUpgradeReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgHeroUpgradeReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgHeroUpgradeReq;

            /**
             * Creates a plain object from a SlgHeroUpgradeReq message. Also converts values to other types if specified.
             * @param message SlgHeroUpgradeReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgHeroUpgradeReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgHeroUpgradeReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgHeroUpgradeReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgHeroUpgradeResp. */
        interface ISlgHeroUpgradeResp {

            /** SlgHeroUpgradeResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgHeroUpgradeResp hero */
            hero?: (simplegoactor.client.ISlgHeroInfo|null);

            /** SlgHeroUpgradeResp attrs */
            attrs?: (simplegoactor.client.ISlgAttrPanel|null);
        }

        /** Represents a SlgHeroUpgradeResp. */
        class SlgHeroUpgradeResp implements ISlgHeroUpgradeResp {

            /**
             * Constructs a new SlgHeroUpgradeResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgHeroUpgradeResp);

            /** SlgHeroUpgradeResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgHeroUpgradeResp hero. */
            public hero?: (simplegoactor.client.ISlgHeroInfo|null);

            /** SlgHeroUpgradeResp attrs. */
            public attrs?: (simplegoactor.client.ISlgAttrPanel|null);

            /**
             * Creates a new SlgHeroUpgradeResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgHeroUpgradeResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgHeroUpgradeResp): simplegoactor.client.SlgHeroUpgradeResp;

            /**
             * Encodes the specified SlgHeroUpgradeResp message. Does not implicitly {@link simplegoactor.client.SlgHeroUpgradeResp.verify|verify} messages.
             * @param message SlgHeroUpgradeResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgHeroUpgradeResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgHeroUpgradeResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgHeroUpgradeResp.verify|verify} messages.
             * @param message SlgHeroUpgradeResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgHeroUpgradeResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgHeroUpgradeResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgHeroUpgradeResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgHeroUpgradeResp;

            /**
             * Decodes a SlgHeroUpgradeResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgHeroUpgradeResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgHeroUpgradeResp;

            /**
             * Verifies a SlgHeroUpgradeResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgHeroUpgradeResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgHeroUpgradeResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgHeroUpgradeResp;

            /**
             * Creates a plain object from a SlgHeroUpgradeResp message. Also converts values to other types if specified.
             * @param message SlgHeroUpgradeResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgHeroUpgradeResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgHeroUpgradeResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgHeroUpgradeResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgHeroStarUpReq. */
        interface ISlgHeroStarUpReq {

            /** SlgHeroStarUpReq hero_id */
            hero_id?: (number|null);
        }

        /** Represents a SlgHeroStarUpReq. */
        class SlgHeroStarUpReq implements ISlgHeroStarUpReq {

            /**
             * Constructs a new SlgHeroStarUpReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgHeroStarUpReq);

            /** SlgHeroStarUpReq hero_id. */
            public hero_id: number;

            /**
             * Creates a new SlgHeroStarUpReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgHeroStarUpReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgHeroStarUpReq): simplegoactor.client.SlgHeroStarUpReq;

            /**
             * Encodes the specified SlgHeroStarUpReq message. Does not implicitly {@link simplegoactor.client.SlgHeroStarUpReq.verify|verify} messages.
             * @param message SlgHeroStarUpReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgHeroStarUpReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgHeroStarUpReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgHeroStarUpReq.verify|verify} messages.
             * @param message SlgHeroStarUpReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgHeroStarUpReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgHeroStarUpReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgHeroStarUpReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgHeroStarUpReq;

            /**
             * Decodes a SlgHeroStarUpReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgHeroStarUpReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgHeroStarUpReq;

            /**
             * Verifies a SlgHeroStarUpReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgHeroStarUpReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgHeroStarUpReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgHeroStarUpReq;

            /**
             * Creates a plain object from a SlgHeroStarUpReq message. Also converts values to other types if specified.
             * @param message SlgHeroStarUpReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgHeroStarUpReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgHeroStarUpReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgHeroStarUpReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgHeroStarUpResp. */
        interface ISlgHeroStarUpResp {

            /** SlgHeroStarUpResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgHeroStarUpResp hero */
            hero?: (simplegoactor.client.ISlgHeroInfo|null);

            /** SlgHeroStarUpResp attrs */
            attrs?: (simplegoactor.client.ISlgAttrPanel|null);
        }

        /** Represents a SlgHeroStarUpResp. */
        class SlgHeroStarUpResp implements ISlgHeroStarUpResp {

            /**
             * Constructs a new SlgHeroStarUpResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgHeroStarUpResp);

            /** SlgHeroStarUpResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgHeroStarUpResp hero. */
            public hero?: (simplegoactor.client.ISlgHeroInfo|null);

            /** SlgHeroStarUpResp attrs. */
            public attrs?: (simplegoactor.client.ISlgAttrPanel|null);

            /**
             * Creates a new SlgHeroStarUpResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgHeroStarUpResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgHeroStarUpResp): simplegoactor.client.SlgHeroStarUpResp;

            /**
             * Encodes the specified SlgHeroStarUpResp message. Does not implicitly {@link simplegoactor.client.SlgHeroStarUpResp.verify|verify} messages.
             * @param message SlgHeroStarUpResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgHeroStarUpResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgHeroStarUpResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgHeroStarUpResp.verify|verify} messages.
             * @param message SlgHeroStarUpResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgHeroStarUpResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgHeroStarUpResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgHeroStarUpResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgHeroStarUpResp;

            /**
             * Decodes a SlgHeroStarUpResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgHeroStarUpResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgHeroStarUpResp;

            /**
             * Verifies a SlgHeroStarUpResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgHeroStarUpResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgHeroStarUpResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgHeroStarUpResp;

            /**
             * Creates a plain object from a SlgHeroStarUpResp message. Also converts values to other types if specified.
             * @param message SlgHeroStarUpResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgHeroStarUpResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgHeroStarUpResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgHeroStarUpResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgHeroSkillUpReq. */
        interface ISlgHeroSkillUpReq {

            /** SlgHeroSkillUpReq hero_id */
            hero_id?: (number|null);

            /** SlgHeroSkillUpReq skill_slot */
            skill_slot?: (number|null);
        }

        /** Represents a SlgHeroSkillUpReq. */
        class SlgHeroSkillUpReq implements ISlgHeroSkillUpReq {

            /**
             * Constructs a new SlgHeroSkillUpReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgHeroSkillUpReq);

            /** SlgHeroSkillUpReq hero_id. */
            public hero_id: number;

            /** SlgHeroSkillUpReq skill_slot. */
            public skill_slot: number;

            /**
             * Creates a new SlgHeroSkillUpReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgHeroSkillUpReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgHeroSkillUpReq): simplegoactor.client.SlgHeroSkillUpReq;

            /**
             * Encodes the specified SlgHeroSkillUpReq message. Does not implicitly {@link simplegoactor.client.SlgHeroSkillUpReq.verify|verify} messages.
             * @param message SlgHeroSkillUpReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgHeroSkillUpReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgHeroSkillUpReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgHeroSkillUpReq.verify|verify} messages.
             * @param message SlgHeroSkillUpReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgHeroSkillUpReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgHeroSkillUpReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgHeroSkillUpReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgHeroSkillUpReq;

            /**
             * Decodes a SlgHeroSkillUpReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgHeroSkillUpReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgHeroSkillUpReq;

            /**
             * Verifies a SlgHeroSkillUpReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgHeroSkillUpReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgHeroSkillUpReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgHeroSkillUpReq;

            /**
             * Creates a plain object from a SlgHeroSkillUpReq message. Also converts values to other types if specified.
             * @param message SlgHeroSkillUpReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgHeroSkillUpReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgHeroSkillUpReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgHeroSkillUpReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgHeroSkillUpResp. */
        interface ISlgHeroSkillUpResp {

            /** SlgHeroSkillUpResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgHeroSkillUpResp hero */
            hero?: (simplegoactor.client.ISlgHeroInfo|null);

            /** SlgHeroSkillUpResp attrs */
            attrs?: (simplegoactor.client.ISlgAttrPanel|null);
        }

        /** Represents a SlgHeroSkillUpResp. */
        class SlgHeroSkillUpResp implements ISlgHeroSkillUpResp {

            /**
             * Constructs a new SlgHeroSkillUpResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgHeroSkillUpResp);

            /** SlgHeroSkillUpResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgHeroSkillUpResp hero. */
            public hero?: (simplegoactor.client.ISlgHeroInfo|null);

            /** SlgHeroSkillUpResp attrs. */
            public attrs?: (simplegoactor.client.ISlgAttrPanel|null);

            /**
             * Creates a new SlgHeroSkillUpResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgHeroSkillUpResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgHeroSkillUpResp): simplegoactor.client.SlgHeroSkillUpResp;

            /**
             * Encodes the specified SlgHeroSkillUpResp message. Does not implicitly {@link simplegoactor.client.SlgHeroSkillUpResp.verify|verify} messages.
             * @param message SlgHeroSkillUpResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgHeroSkillUpResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgHeroSkillUpResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgHeroSkillUpResp.verify|verify} messages.
             * @param message SlgHeroSkillUpResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgHeroSkillUpResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgHeroSkillUpResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgHeroSkillUpResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgHeroSkillUpResp;

            /**
             * Decodes a SlgHeroSkillUpResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgHeroSkillUpResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgHeroSkillUpResp;

            /**
             * Verifies a SlgHeroSkillUpResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgHeroSkillUpResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgHeroSkillUpResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgHeroSkillUpResp;

            /**
             * Creates a plain object from a SlgHeroSkillUpResp message. Also converts values to other types if specified.
             * @param message SlgHeroSkillUpResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgHeroSkillUpResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgHeroSkillUpResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgHeroSkillUpResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgFormationSaveReq. */
        interface ISlgFormationSaveReq {

            /** SlgFormationSaveReq preset */
            preset?: (simplegoactor.client.ISlgFormationPreset|null);
        }

        /** Represents a SlgFormationSaveReq. */
        class SlgFormationSaveReq implements ISlgFormationSaveReq {

            /**
             * Constructs a new SlgFormationSaveReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgFormationSaveReq);

            /** SlgFormationSaveReq preset. */
            public preset?: (simplegoactor.client.ISlgFormationPreset|null);

            /**
             * Creates a new SlgFormationSaveReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgFormationSaveReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgFormationSaveReq): simplegoactor.client.SlgFormationSaveReq;

            /**
             * Encodes the specified SlgFormationSaveReq message. Does not implicitly {@link simplegoactor.client.SlgFormationSaveReq.verify|verify} messages.
             * @param message SlgFormationSaveReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgFormationSaveReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgFormationSaveReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgFormationSaveReq.verify|verify} messages.
             * @param message SlgFormationSaveReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgFormationSaveReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgFormationSaveReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgFormationSaveReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgFormationSaveReq;

            /**
             * Decodes a SlgFormationSaveReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgFormationSaveReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgFormationSaveReq;

            /**
             * Verifies a SlgFormationSaveReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgFormationSaveReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgFormationSaveReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgFormationSaveReq;

            /**
             * Creates a plain object from a SlgFormationSaveReq message. Also converts values to other types if specified.
             * @param message SlgFormationSaveReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgFormationSaveReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgFormationSaveReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgFormationSaveReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgFormationSaveResp. */
        interface ISlgFormationSaveResp {

            /** SlgFormationSaveResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgFormationSaveResp presets */
            presets?: (simplegoactor.client.ISlgFormationPreset[]|null);
        }

        /** Represents a SlgFormationSaveResp. */
        class SlgFormationSaveResp implements ISlgFormationSaveResp {

            /**
             * Constructs a new SlgFormationSaveResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgFormationSaveResp);

            /** SlgFormationSaveResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgFormationSaveResp presets. */
            public presets: simplegoactor.client.ISlgFormationPreset[];

            /**
             * Creates a new SlgFormationSaveResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgFormationSaveResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgFormationSaveResp): simplegoactor.client.SlgFormationSaveResp;

            /**
             * Encodes the specified SlgFormationSaveResp message. Does not implicitly {@link simplegoactor.client.SlgFormationSaveResp.verify|verify} messages.
             * @param message SlgFormationSaveResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgFormationSaveResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgFormationSaveResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgFormationSaveResp.verify|verify} messages.
             * @param message SlgFormationSaveResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgFormationSaveResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgFormationSaveResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgFormationSaveResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgFormationSaveResp;

            /**
             * Decodes a SlgFormationSaveResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgFormationSaveResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgFormationSaveResp;

            /**
             * Verifies a SlgFormationSaveResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgFormationSaveResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgFormationSaveResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgFormationSaveResp;

            /**
             * Creates a plain object from a SlgFormationSaveResp message. Also converts values to other types if specified.
             * @param message SlgFormationSaveResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgFormationSaveResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgFormationSaveResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgFormationSaveResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgCityUpdatePush. */
        interface ISlgCityUpdatePush {

            /** SlgCityUpdatePush city */
            city?: (simplegoactor.client.ISlgCitySnapshot|null);
        }

        /** Represents a SlgCityUpdatePush. */
        class SlgCityUpdatePush implements ISlgCityUpdatePush {

            /**
             * Constructs a new SlgCityUpdatePush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgCityUpdatePush);

            /** SlgCityUpdatePush city. */
            public city?: (simplegoactor.client.ISlgCitySnapshot|null);

            /**
             * Creates a new SlgCityUpdatePush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgCityUpdatePush instance
             */
            public static create(properties?: simplegoactor.client.ISlgCityUpdatePush): simplegoactor.client.SlgCityUpdatePush;

            /**
             * Encodes the specified SlgCityUpdatePush message. Does not implicitly {@link simplegoactor.client.SlgCityUpdatePush.verify|verify} messages.
             * @param message SlgCityUpdatePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgCityUpdatePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgCityUpdatePush message, length delimited. Does not implicitly {@link simplegoactor.client.SlgCityUpdatePush.verify|verify} messages.
             * @param message SlgCityUpdatePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgCityUpdatePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgCityUpdatePush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgCityUpdatePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgCityUpdatePush;

            /**
             * Decodes a SlgCityUpdatePush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgCityUpdatePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgCityUpdatePush;

            /**
             * Verifies a SlgCityUpdatePush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgCityUpdatePush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgCityUpdatePush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgCityUpdatePush;

            /**
             * Creates a plain object from a SlgCityUpdatePush message. Also converts values to other types if specified.
             * @param message SlgCityUpdatePush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgCityUpdatePush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgCityUpdatePush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgCityUpdatePush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgQueueFinishPush. */
        interface ISlgQueueFinishPush {

            /** SlgQueueFinishPush queue_id */
            queue_id?: (string|null);

            /** SlgQueueFinishPush queue_type */
            queue_type?: (number|null);

            /** SlgQueueFinishPush target_id */
            target_id?: (number|null);

            /** SlgQueueFinishPush result_count */
            result_count?: (number|null);

            /** SlgQueueFinishPush city */
            city?: (simplegoactor.client.ISlgCitySnapshot|null);
        }

        /** Represents a SlgQueueFinishPush. */
        class SlgQueueFinishPush implements ISlgQueueFinishPush {

            /**
             * Constructs a new SlgQueueFinishPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgQueueFinishPush);

            /** SlgQueueFinishPush queue_id. */
            public queue_id: string;

            /** SlgQueueFinishPush queue_type. */
            public queue_type: number;

            /** SlgQueueFinishPush target_id. */
            public target_id: number;

            /** SlgQueueFinishPush result_count. */
            public result_count: number;

            /** SlgQueueFinishPush city. */
            public city?: (simplegoactor.client.ISlgCitySnapshot|null);

            /**
             * Creates a new SlgQueueFinishPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgQueueFinishPush instance
             */
            public static create(properties?: simplegoactor.client.ISlgQueueFinishPush): simplegoactor.client.SlgQueueFinishPush;

            /**
             * Encodes the specified SlgQueueFinishPush message. Does not implicitly {@link simplegoactor.client.SlgQueueFinishPush.verify|verify} messages.
             * @param message SlgQueueFinishPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgQueueFinishPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgQueueFinishPush message, length delimited. Does not implicitly {@link simplegoactor.client.SlgQueueFinishPush.verify|verify} messages.
             * @param message SlgQueueFinishPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgQueueFinishPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgQueueFinishPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgQueueFinishPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgQueueFinishPush;

            /**
             * Decodes a SlgQueueFinishPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgQueueFinishPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgQueueFinishPush;

            /**
             * Verifies a SlgQueueFinishPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgQueueFinishPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgQueueFinishPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgQueueFinishPush;

            /**
             * Creates a plain object from a SlgQueueFinishPush message. Also converts values to other types if specified.
             * @param message SlgQueueFinishPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgQueueFinishPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgQueueFinishPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgQueueFinishPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgAttrUpdatePush. */
        interface ISlgAttrUpdatePush {

            /** SlgAttrUpdatePush attrs */
            attrs?: (simplegoactor.client.ISlgAttrPanel|null);
        }

        /** Represents a SlgAttrUpdatePush. */
        class SlgAttrUpdatePush implements ISlgAttrUpdatePush {

            /**
             * Constructs a new SlgAttrUpdatePush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgAttrUpdatePush);

            /** SlgAttrUpdatePush attrs. */
            public attrs?: (simplegoactor.client.ISlgAttrPanel|null);

            /**
             * Creates a new SlgAttrUpdatePush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgAttrUpdatePush instance
             */
            public static create(properties?: simplegoactor.client.ISlgAttrUpdatePush): simplegoactor.client.SlgAttrUpdatePush;

            /**
             * Encodes the specified SlgAttrUpdatePush message. Does not implicitly {@link simplegoactor.client.SlgAttrUpdatePush.verify|verify} messages.
             * @param message SlgAttrUpdatePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgAttrUpdatePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgAttrUpdatePush message, length delimited. Does not implicitly {@link simplegoactor.client.SlgAttrUpdatePush.verify|verify} messages.
             * @param message SlgAttrUpdatePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgAttrUpdatePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgAttrUpdatePush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgAttrUpdatePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgAttrUpdatePush;

            /**
             * Decodes a SlgAttrUpdatePush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgAttrUpdatePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgAttrUpdatePush;

            /**
             * Verifies a SlgAttrUpdatePush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgAttrUpdatePush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgAttrUpdatePush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgAttrUpdatePush;

            /**
             * Creates a plain object from a SlgAttrUpdatePush message. Also converts values to other types if specified.
             * @param message SlgAttrUpdatePush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgAttrUpdatePush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgAttrUpdatePush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgAttrUpdatePush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgBuildingInfo. */
        interface ISlgBuildingInfo {

            /** SlgBuildingInfo building_type */
            building_type?: (number|null);

            /** SlgBuildingInfo level */
            level?: (number|null);

            /** SlgBuildingInfo pending_resource */
            pending_resource?: (number|Long|null);
        }

        /** Represents a SlgBuildingInfo. */
        class SlgBuildingInfo implements ISlgBuildingInfo {

            /**
             * Constructs a new SlgBuildingInfo.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgBuildingInfo);

            /** SlgBuildingInfo building_type. */
            public building_type: number;

            /** SlgBuildingInfo level. */
            public level: number;

            /** SlgBuildingInfo pending_resource. */
            public pending_resource: (number|Long);

            /**
             * Creates a new SlgBuildingInfo instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgBuildingInfo instance
             */
            public static create(properties?: simplegoactor.client.ISlgBuildingInfo): simplegoactor.client.SlgBuildingInfo;

            /**
             * Encodes the specified SlgBuildingInfo message. Does not implicitly {@link simplegoactor.client.SlgBuildingInfo.verify|verify} messages.
             * @param message SlgBuildingInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgBuildingInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgBuildingInfo message, length delimited. Does not implicitly {@link simplegoactor.client.SlgBuildingInfo.verify|verify} messages.
             * @param message SlgBuildingInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgBuildingInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgBuildingInfo message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgBuildingInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgBuildingInfo;

            /**
             * Decodes a SlgBuildingInfo message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgBuildingInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgBuildingInfo;

            /**
             * Verifies a SlgBuildingInfo message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgBuildingInfo message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgBuildingInfo
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgBuildingInfo;

            /**
             * Creates a plain object from a SlgBuildingInfo message. Also converts values to other types if specified.
             * @param message SlgBuildingInfo
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgBuildingInfo, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgBuildingInfo to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgBuildingInfo
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgQueueInfo. */
        interface ISlgQueueInfo {

            /** SlgQueueInfo queue_id */
            queue_id?: (string|null);

            /** SlgQueueInfo queue_type */
            queue_type?: (number|null);

            /** SlgQueueInfo target_id */
            target_id?: (number|null);

            /** SlgQueueInfo target_level */
            target_level?: (number|null);

            /** SlgQueueInfo start_time_ms */
            start_time_ms?: (number|Long|null);

            /** SlgQueueInfo finish_time_ms */
            finish_time_ms?: (number|Long|null);

            /** SlgQueueInfo help_count */
            help_count?: (number|null);

            /** SlgQueueInfo max_help_count */
            max_help_count?: (number|null);

            /** SlgQueueInfo help_requested */
            help_requested?: (boolean|null);
        }

        /** Represents a SlgQueueInfo. */
        class SlgQueueInfo implements ISlgQueueInfo {

            /**
             * Constructs a new SlgQueueInfo.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgQueueInfo);

            /** SlgQueueInfo queue_id. */
            public queue_id: string;

            /** SlgQueueInfo queue_type. */
            public queue_type: number;

            /** SlgQueueInfo target_id. */
            public target_id: number;

            /** SlgQueueInfo target_level. */
            public target_level: number;

            /** SlgQueueInfo start_time_ms. */
            public start_time_ms: (number|Long);

            /** SlgQueueInfo finish_time_ms. */
            public finish_time_ms: (number|Long);

            /** SlgQueueInfo help_count. */
            public help_count: number;

            /** SlgQueueInfo max_help_count. */
            public max_help_count: number;

            /** SlgQueueInfo help_requested. */
            public help_requested: boolean;

            /**
             * Creates a new SlgQueueInfo instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgQueueInfo instance
             */
            public static create(properties?: simplegoactor.client.ISlgQueueInfo): simplegoactor.client.SlgQueueInfo;

            /**
             * Encodes the specified SlgQueueInfo message. Does not implicitly {@link simplegoactor.client.SlgQueueInfo.verify|verify} messages.
             * @param message SlgQueueInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgQueueInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgQueueInfo message, length delimited. Does not implicitly {@link simplegoactor.client.SlgQueueInfo.verify|verify} messages.
             * @param message SlgQueueInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgQueueInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgQueueInfo message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgQueueInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgQueueInfo;

            /**
             * Decodes a SlgQueueInfo message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgQueueInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgQueueInfo;

            /**
             * Verifies a SlgQueueInfo message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgQueueInfo message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgQueueInfo
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgQueueInfo;

            /**
             * Creates a plain object from a SlgQueueInfo message. Also converts values to other types if specified.
             * @param message SlgQueueInfo
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgQueueInfo, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgQueueInfo to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgQueueInfo
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgHeroInfo. */
        interface ISlgHeroInfo {

            /** SlgHeroInfo hero_id */
            hero_id?: (number|null);

            /** SlgHeroInfo level */
            level?: (number|null);

            /** SlgHeroInfo exp */
            exp?: (number|null);

            /** SlgHeroInfo star */
            star?: (number|null);

            /** SlgHeroInfo active_skill_lv */
            active_skill_lv?: (number|null);

            /** SlgHeroInfo passive_skill_lv */
            passive_skill_lv?: (number|null);

            /** SlgHeroInfo lead_capacity */
            lead_capacity?: (number|null);

            /** SlgHeroInfo deployed_troop_id */
            deployed_troop_id?: (number|Long|null);
        }

        /** Represents a SlgHeroInfo. */
        class SlgHeroInfo implements ISlgHeroInfo {

            /**
             * Constructs a new SlgHeroInfo.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgHeroInfo);

            /** SlgHeroInfo hero_id. */
            public hero_id: number;

            /** SlgHeroInfo level. */
            public level: number;

            /** SlgHeroInfo exp. */
            public exp: number;

            /** SlgHeroInfo star. */
            public star: number;

            /** SlgHeroInfo active_skill_lv. */
            public active_skill_lv: number;

            /** SlgHeroInfo passive_skill_lv. */
            public passive_skill_lv: number;

            /** SlgHeroInfo lead_capacity. */
            public lead_capacity: number;

            /** SlgHeroInfo deployed_troop_id. */
            public deployed_troop_id: (number|Long);

            /**
             * Creates a new SlgHeroInfo instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgHeroInfo instance
             */
            public static create(properties?: simplegoactor.client.ISlgHeroInfo): simplegoactor.client.SlgHeroInfo;

            /**
             * Encodes the specified SlgHeroInfo message. Does not implicitly {@link simplegoactor.client.SlgHeroInfo.verify|verify} messages.
             * @param message SlgHeroInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgHeroInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgHeroInfo message, length delimited. Does not implicitly {@link simplegoactor.client.SlgHeroInfo.verify|verify} messages.
             * @param message SlgHeroInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgHeroInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgHeroInfo message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgHeroInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgHeroInfo;

            /**
             * Decodes a SlgHeroInfo message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgHeroInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgHeroInfo;

            /**
             * Verifies a SlgHeroInfo message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgHeroInfo message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgHeroInfo
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgHeroInfo;

            /**
             * Creates a plain object from a SlgHeroInfo message. Also converts values to other types if specified.
             * @param message SlgHeroInfo
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgHeroInfo, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgHeroInfo to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgHeroInfo
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgFormationPreset. */
        interface ISlgFormationPreset {

            /** SlgFormationPreset slot_index */
            slot_index?: (number|null);

            /** SlgFormationPreset name */
            name?: (string|null);

            /** SlgFormationPreset hero_ids */
            hero_ids?: (number[]|null);

            /** SlgFormationPreset unit_id_2_count_map */
            unit_id_2_count_map?: ({ [k: string]: number }|null);
        }

        /** Represents a SlgFormationPreset. */
        class SlgFormationPreset implements ISlgFormationPreset {

            /**
             * Constructs a new SlgFormationPreset.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgFormationPreset);

            /** SlgFormationPreset slot_index. */
            public slot_index: number;

            /** SlgFormationPreset name. */
            public name: string;

            /** SlgFormationPreset hero_ids. */
            public hero_ids: number[];

            /** SlgFormationPreset unit_id_2_count_map. */
            public unit_id_2_count_map: { [k: string]: number };

            /**
             * Creates a new SlgFormationPreset instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgFormationPreset instance
             */
            public static create(properties?: simplegoactor.client.ISlgFormationPreset): simplegoactor.client.SlgFormationPreset;

            /**
             * Encodes the specified SlgFormationPreset message. Does not implicitly {@link simplegoactor.client.SlgFormationPreset.verify|verify} messages.
             * @param message SlgFormationPreset message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgFormationPreset, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgFormationPreset message, length delimited. Does not implicitly {@link simplegoactor.client.SlgFormationPreset.verify|verify} messages.
             * @param message SlgFormationPreset message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgFormationPreset, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgFormationPreset message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgFormationPreset
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgFormationPreset;

            /**
             * Decodes a SlgFormationPreset message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgFormationPreset
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgFormationPreset;

            /**
             * Verifies a SlgFormationPreset message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgFormationPreset message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgFormationPreset
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgFormationPreset;

            /**
             * Creates a plain object from a SlgFormationPreset message. Also converts values to other types if specified.
             * @param message SlgFormationPreset
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgFormationPreset, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgFormationPreset to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgFormationPreset
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgAttrSourceEntry. */
        interface ISlgAttrSourceEntry {

            /** SlgAttrSourceEntry attr_type */
            attr_type?: (number|null);

            /** SlgAttrSourceEntry total_value */
            total_value?: (number|Long|null);

            /** SlgAttrSourceEntry from_build */
            from_build?: (number|Long|null);

            /** SlgAttrSourceEntry from_tech */
            from_tech?: (number|Long|null);

            /** SlgAttrSourceEntry from_hero */
            from_hero?: (number|Long|null);

            /** SlgAttrSourceEntry from_alliance */
            from_alliance?: (number|Long|null);

            /** SlgAttrSourceEntry from_buff */
            from_buff?: (number|Long|null);
        }

        /** Represents a SlgAttrSourceEntry. */
        class SlgAttrSourceEntry implements ISlgAttrSourceEntry {

            /**
             * Constructs a new SlgAttrSourceEntry.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgAttrSourceEntry);

            /** SlgAttrSourceEntry attr_type. */
            public attr_type: number;

            /** SlgAttrSourceEntry total_value. */
            public total_value: (number|Long);

            /** SlgAttrSourceEntry from_build. */
            public from_build: (number|Long);

            /** SlgAttrSourceEntry from_tech. */
            public from_tech: (number|Long);

            /** SlgAttrSourceEntry from_hero. */
            public from_hero: (number|Long);

            /** SlgAttrSourceEntry from_alliance. */
            public from_alliance: (number|Long);

            /** SlgAttrSourceEntry from_buff. */
            public from_buff: (number|Long);

            /**
             * Creates a new SlgAttrSourceEntry instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgAttrSourceEntry instance
             */
            public static create(properties?: simplegoactor.client.ISlgAttrSourceEntry): simplegoactor.client.SlgAttrSourceEntry;

            /**
             * Encodes the specified SlgAttrSourceEntry message. Does not implicitly {@link simplegoactor.client.SlgAttrSourceEntry.verify|verify} messages.
             * @param message SlgAttrSourceEntry message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgAttrSourceEntry, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgAttrSourceEntry message, length delimited. Does not implicitly {@link simplegoactor.client.SlgAttrSourceEntry.verify|verify} messages.
             * @param message SlgAttrSourceEntry message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgAttrSourceEntry, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgAttrSourceEntry message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgAttrSourceEntry
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgAttrSourceEntry;

            /**
             * Decodes a SlgAttrSourceEntry message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgAttrSourceEntry
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgAttrSourceEntry;

            /**
             * Verifies a SlgAttrSourceEntry message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgAttrSourceEntry message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgAttrSourceEntry
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgAttrSourceEntry;

            /**
             * Creates a plain object from a SlgAttrSourceEntry message. Also converts values to other types if specified.
             * @param message SlgAttrSourceEntry
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgAttrSourceEntry, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgAttrSourceEntry to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgAttrSourceEntry
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgAttrPanel. */
        interface ISlgAttrPanel {

            /** SlgAttrPanel total_power */
            total_power?: (number|Long|null);

            /** SlgAttrPanel march_queue_limit */
            march_queue_limit?: (number|null);

            /** SlgAttrPanel hospital_cap */
            hospital_cap?: (number|null);

            /** SlgAttrPanel warehouse_protect_cap */
            warehouse_protect_cap?: (number|Long|null);

            /** SlgAttrPanel entries */
            entries?: (simplegoactor.client.ISlgAttrSourceEntry[]|null);
        }

        /** Represents a SlgAttrPanel. */
        class SlgAttrPanel implements ISlgAttrPanel {

            /**
             * Constructs a new SlgAttrPanel.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgAttrPanel);

            /** SlgAttrPanel total_power. */
            public total_power: (number|Long);

            /** SlgAttrPanel march_queue_limit. */
            public march_queue_limit: number;

            /** SlgAttrPanel hospital_cap. */
            public hospital_cap: number;

            /** SlgAttrPanel warehouse_protect_cap. */
            public warehouse_protect_cap: (number|Long);

            /** SlgAttrPanel entries. */
            public entries: simplegoactor.client.ISlgAttrSourceEntry[];

            /**
             * Creates a new SlgAttrPanel instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgAttrPanel instance
             */
            public static create(properties?: simplegoactor.client.ISlgAttrPanel): simplegoactor.client.SlgAttrPanel;

            /**
             * Encodes the specified SlgAttrPanel message. Does not implicitly {@link simplegoactor.client.SlgAttrPanel.verify|verify} messages.
             * @param message SlgAttrPanel message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgAttrPanel, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgAttrPanel message, length delimited. Does not implicitly {@link simplegoactor.client.SlgAttrPanel.verify|verify} messages.
             * @param message SlgAttrPanel message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgAttrPanel, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgAttrPanel message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgAttrPanel
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgAttrPanel;

            /**
             * Decodes a SlgAttrPanel message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgAttrPanel
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgAttrPanel;

            /**
             * Verifies a SlgAttrPanel message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgAttrPanel message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgAttrPanel
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgAttrPanel;

            /**
             * Creates a plain object from a SlgAttrPanel message. Also converts values to other types if specified.
             * @param message SlgAttrPanel
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgAttrPanel, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgAttrPanel to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgAttrPanel
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgCitySnapshot. */
        interface ISlgCitySnapshot {

            /** SlgCitySnapshot home_sector_id */
            home_sector_id?: (number|null);

            /** SlgCitySnapshot current_server_id */
            current_server_id?: (number|null);

            /** SlgCitySnapshot city_obj_id */
            city_obj_id?: (number|Long|null);

            /** SlgCitySnapshot city_x */
            city_x?: (number|null);

            /** SlgCitySnapshot city_y */
            city_y?: (number|null);

            /** SlgCitySnapshot food */
            food?: (number|Long|null);

            /** SlgCitySnapshot wood */
            wood?: (number|Long|null);

            /** SlgCitySnapshot stone */
            stone?: (number|Long|null);

            /** SlgCitySnapshot gold */
            gold?: (number|Long|null);

            /** SlgCitySnapshot stamina */
            stamina?: (number|null);

            /** SlgCitySnapshot max_stamina */
            max_stamina?: (number|null);

            /** SlgCitySnapshot shield_end_ms */
            shield_end_ms?: (number|Long|null);

            /** SlgCitySnapshot wall_hp */
            wall_hp?: (number|null);

            /** SlgCitySnapshot max_wall_hp */
            max_wall_hp?: (number|null);

            /** SlgCitySnapshot burn_end_ms */
            burn_end_ms?: (number|Long|null);

            /** SlgCitySnapshot buildings */
            buildings?: (simplegoactor.client.ISlgBuildingInfo[]|null);

            /** SlgCitySnapshot queues */
            queues?: (simplegoactor.client.ISlgQueueInfo[]|null);

            /** SlgCitySnapshot tech_levels */
            tech_levels?: ({ [k: string]: number }|null);

            /** SlgCitySnapshot idle_troops */
            idle_troops?: ({ [k: string]: number }|null);

            /** SlgCitySnapshot wounded_troops */
            wounded_troops?: ({ [k: string]: number }|null);

            /** SlgCitySnapshot heroes */
            heroes?: (simplegoactor.client.ISlgHeroInfo[]|null);

            /** SlgCitySnapshot presets */
            presets?: (simplegoactor.client.ISlgFormationPreset[]|null);

            /** SlgCitySnapshot attrs */
            attrs?: (simplegoactor.client.ISlgAttrPanel|null);

            /** SlgCitySnapshot server_time_ms */
            server_time_ms?: (number|Long|null);
        }

        /** Represents a SlgCitySnapshot. */
        class SlgCitySnapshot implements ISlgCitySnapshot {

            /**
             * Constructs a new SlgCitySnapshot.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgCitySnapshot);

            /** SlgCitySnapshot home_sector_id. */
            public home_sector_id: number;

            /** SlgCitySnapshot current_server_id. */
            public current_server_id: number;

            /** SlgCitySnapshot city_obj_id. */
            public city_obj_id: (number|Long);

            /** SlgCitySnapshot city_x. */
            public city_x: number;

            /** SlgCitySnapshot city_y. */
            public city_y: number;

            /** SlgCitySnapshot food. */
            public food: (number|Long);

            /** SlgCitySnapshot wood. */
            public wood: (number|Long);

            /** SlgCitySnapshot stone. */
            public stone: (number|Long);

            /** SlgCitySnapshot gold. */
            public gold: (number|Long);

            /** SlgCitySnapshot stamina. */
            public stamina: number;

            /** SlgCitySnapshot max_stamina. */
            public max_stamina: number;

            /** SlgCitySnapshot shield_end_ms. */
            public shield_end_ms: (number|Long);

            /** SlgCitySnapshot wall_hp. */
            public wall_hp: number;

            /** SlgCitySnapshot max_wall_hp. */
            public max_wall_hp: number;

            /** SlgCitySnapshot burn_end_ms. */
            public burn_end_ms: (number|Long);

            /** SlgCitySnapshot buildings. */
            public buildings: simplegoactor.client.ISlgBuildingInfo[];

            /** SlgCitySnapshot queues. */
            public queues: simplegoactor.client.ISlgQueueInfo[];

            /** SlgCitySnapshot tech_levels. */
            public tech_levels: { [k: string]: number };

            /** SlgCitySnapshot idle_troops. */
            public idle_troops: { [k: string]: number };

            /** SlgCitySnapshot wounded_troops. */
            public wounded_troops: { [k: string]: number };

            /** SlgCitySnapshot heroes. */
            public heroes: simplegoactor.client.ISlgHeroInfo[];

            /** SlgCitySnapshot presets. */
            public presets: simplegoactor.client.ISlgFormationPreset[];

            /** SlgCitySnapshot attrs. */
            public attrs?: (simplegoactor.client.ISlgAttrPanel|null);

            /** SlgCitySnapshot server_time_ms. */
            public server_time_ms: (number|Long);

            /**
             * Creates a new SlgCitySnapshot instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgCitySnapshot instance
             */
            public static create(properties?: simplegoactor.client.ISlgCitySnapshot): simplegoactor.client.SlgCitySnapshot;

            /**
             * Encodes the specified SlgCitySnapshot message. Does not implicitly {@link simplegoactor.client.SlgCitySnapshot.verify|verify} messages.
             * @param message SlgCitySnapshot message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgCitySnapshot, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgCitySnapshot message, length delimited. Does not implicitly {@link simplegoactor.client.SlgCitySnapshot.verify|verify} messages.
             * @param message SlgCitySnapshot message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgCitySnapshot, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgCitySnapshot message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgCitySnapshot
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgCitySnapshot;

            /**
             * Decodes a SlgCitySnapshot message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgCitySnapshot
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgCitySnapshot;

            /**
             * Verifies a SlgCitySnapshot message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgCitySnapshot message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgCitySnapshot
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgCitySnapshot;

            /**
             * Creates a plain object from a SlgCitySnapshot message. Also converts values to other types if specified.
             * @param message SlgCitySnapshot
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgCitySnapshot, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgCitySnapshot to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgCitySnapshot
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgViewportSubscribeReq. */
        interface ISlgViewportSubscribeReq {

            /** SlgViewportSubscribeReq min_x */
            min_x?: (number|null);

            /** SlgViewportSubscribeReq min_y */
            min_y?: (number|null);

            /** SlgViewportSubscribeReq max_x */
            max_x?: (number|null);

            /** SlgViewportSubscribeReq max_y */
            max_y?: (number|null);

            /** SlgViewportSubscribeReq zoom_lod */
            zoom_lod?: (number|null);
        }

        /** Represents a SlgViewportSubscribeReq. */
        class SlgViewportSubscribeReq implements ISlgViewportSubscribeReq {

            /**
             * Constructs a new SlgViewportSubscribeReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgViewportSubscribeReq);

            /** SlgViewportSubscribeReq min_x. */
            public min_x: number;

            /** SlgViewportSubscribeReq min_y. */
            public min_y: number;

            /** SlgViewportSubscribeReq max_x. */
            public max_x: number;

            /** SlgViewportSubscribeReq max_y. */
            public max_y: number;

            /** SlgViewportSubscribeReq zoom_lod. */
            public zoom_lod: number;

            /**
             * Creates a new SlgViewportSubscribeReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgViewportSubscribeReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgViewportSubscribeReq): simplegoactor.client.SlgViewportSubscribeReq;

            /**
             * Encodes the specified SlgViewportSubscribeReq message. Does not implicitly {@link simplegoactor.client.SlgViewportSubscribeReq.verify|verify} messages.
             * @param message SlgViewportSubscribeReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgViewportSubscribeReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgViewportSubscribeReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgViewportSubscribeReq.verify|verify} messages.
             * @param message SlgViewportSubscribeReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgViewportSubscribeReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgViewportSubscribeReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgViewportSubscribeReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgViewportSubscribeReq;

            /**
             * Decodes a SlgViewportSubscribeReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgViewportSubscribeReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgViewportSubscribeReq;

            /**
             * Verifies a SlgViewportSubscribeReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgViewportSubscribeReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgViewportSubscribeReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgViewportSubscribeReq;

            /**
             * Creates a plain object from a SlgViewportSubscribeReq message. Also converts values to other types if specified.
             * @param message SlgViewportSubscribeReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgViewportSubscribeReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgViewportSubscribeReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgViewportSubscribeReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgViewportSubscribeResp. */
        interface ISlgViewportSubscribeResp {

            /** SlgViewportSubscribeResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgViewportSubscribeResp server_id */
            server_id?: (number|null);
        }

        /** Represents a SlgViewportSubscribeResp. */
        class SlgViewportSubscribeResp implements ISlgViewportSubscribeResp {

            /**
             * Constructs a new SlgViewportSubscribeResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgViewportSubscribeResp);

            /** SlgViewportSubscribeResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgViewportSubscribeResp server_id. */
            public server_id: number;

            /**
             * Creates a new SlgViewportSubscribeResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgViewportSubscribeResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgViewportSubscribeResp): simplegoactor.client.SlgViewportSubscribeResp;

            /**
             * Encodes the specified SlgViewportSubscribeResp message. Does not implicitly {@link simplegoactor.client.SlgViewportSubscribeResp.verify|verify} messages.
             * @param message SlgViewportSubscribeResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgViewportSubscribeResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgViewportSubscribeResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgViewportSubscribeResp.verify|verify} messages.
             * @param message SlgViewportSubscribeResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgViewportSubscribeResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgViewportSubscribeResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgViewportSubscribeResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgViewportSubscribeResp;

            /**
             * Decodes a SlgViewportSubscribeResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgViewportSubscribeResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgViewportSubscribeResp;

            /**
             * Verifies a SlgViewportSubscribeResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgViewportSubscribeResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgViewportSubscribeResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgViewportSubscribeResp;

            /**
             * Creates a plain object from a SlgViewportSubscribeResp message. Also converts values to other types if specified.
             * @param message SlgViewportSubscribeResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgViewportSubscribeResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgViewportSubscribeResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgViewportSubscribeResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgObjDetailReq. */
        interface ISlgObjDetailReq {

            /** SlgObjDetailReq obj_id */
            obj_id?: (number|Long|null);
        }

        /** Represents a SlgObjDetailReq. */
        class SlgObjDetailReq implements ISlgObjDetailReq {

            /**
             * Constructs a new SlgObjDetailReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgObjDetailReq);

            /** SlgObjDetailReq obj_id. */
            public obj_id: (number|Long);

            /**
             * Creates a new SlgObjDetailReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgObjDetailReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgObjDetailReq): simplegoactor.client.SlgObjDetailReq;

            /**
             * Encodes the specified SlgObjDetailReq message. Does not implicitly {@link simplegoactor.client.SlgObjDetailReq.verify|verify} messages.
             * @param message SlgObjDetailReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgObjDetailReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgObjDetailReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgObjDetailReq.verify|verify} messages.
             * @param message SlgObjDetailReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgObjDetailReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgObjDetailReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgObjDetailReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgObjDetailReq;

            /**
             * Decodes a SlgObjDetailReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgObjDetailReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgObjDetailReq;

            /**
             * Verifies a SlgObjDetailReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgObjDetailReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgObjDetailReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgObjDetailReq;

            /**
             * Creates a plain object from a SlgObjDetailReq message. Also converts values to other types if specified.
             * @param message SlgObjDetailReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgObjDetailReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgObjDetailReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgObjDetailReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgObjDetailResp. */
        interface ISlgObjDetailResp {

            /** SlgObjDetailResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgObjDetailResp detail */
            detail?: (simplegoactor.client.ISlgMapObjDetail|null);
        }

        /** Represents a SlgObjDetailResp. */
        class SlgObjDetailResp implements ISlgObjDetailResp {

            /**
             * Constructs a new SlgObjDetailResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgObjDetailResp);

            /** SlgObjDetailResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgObjDetailResp detail. */
            public detail?: (simplegoactor.client.ISlgMapObjDetail|null);

            /**
             * Creates a new SlgObjDetailResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgObjDetailResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgObjDetailResp): simplegoactor.client.SlgObjDetailResp;

            /**
             * Encodes the specified SlgObjDetailResp message. Does not implicitly {@link simplegoactor.client.SlgObjDetailResp.verify|verify} messages.
             * @param message SlgObjDetailResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgObjDetailResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgObjDetailResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgObjDetailResp.verify|verify} messages.
             * @param message SlgObjDetailResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgObjDetailResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgObjDetailResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgObjDetailResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgObjDetailResp;

            /**
             * Decodes a SlgObjDetailResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgObjDetailResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgObjDetailResp;

            /**
             * Verifies a SlgObjDetailResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgObjDetailResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgObjDetailResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgObjDetailResp;

            /**
             * Creates a plain object from a SlgObjDetailResp message. Also converts values to other types if specified.
             * @param message SlgObjDetailResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgObjDetailResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgObjDetailResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgObjDetailResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgMapSearchReq. */
        interface ISlgMapSearchReq {

            /** SlgMapSearchReq obj_type */
            obj_type?: (simplegoactor.client.SlgMapObjType|null);

            /** SlgMapSearchReq level */
            level?: (number|null);
        }

        /** Represents a SlgMapSearchReq. */
        class SlgMapSearchReq implements ISlgMapSearchReq {

            /**
             * Constructs a new SlgMapSearchReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgMapSearchReq);

            /** SlgMapSearchReq obj_type. */
            public obj_type: simplegoactor.client.SlgMapObjType;

            /** SlgMapSearchReq level. */
            public level: number;

            /**
             * Creates a new SlgMapSearchReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgMapSearchReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgMapSearchReq): simplegoactor.client.SlgMapSearchReq;

            /**
             * Encodes the specified SlgMapSearchReq message. Does not implicitly {@link simplegoactor.client.SlgMapSearchReq.verify|verify} messages.
             * @param message SlgMapSearchReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgMapSearchReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgMapSearchReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgMapSearchReq.verify|verify} messages.
             * @param message SlgMapSearchReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgMapSearchReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgMapSearchReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgMapSearchReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgMapSearchReq;

            /**
             * Decodes a SlgMapSearchReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgMapSearchReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgMapSearchReq;

            /**
             * Verifies a SlgMapSearchReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgMapSearchReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgMapSearchReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgMapSearchReq;

            /**
             * Creates a plain object from a SlgMapSearchReq message. Also converts values to other types if specified.
             * @param message SlgMapSearchReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgMapSearchReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgMapSearchReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgMapSearchReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgMapSearchResp. */
        interface ISlgMapSearchResp {

            /** SlgMapSearchResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgMapSearchResp found */
            found?: (boolean|null);

            /** SlgMapSearchResp target */
            target?: (simplegoactor.client.ISlgMapObjBrief|null);
        }

        /** Represents a SlgMapSearchResp. */
        class SlgMapSearchResp implements ISlgMapSearchResp {

            /**
             * Constructs a new SlgMapSearchResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgMapSearchResp);

            /** SlgMapSearchResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgMapSearchResp found. */
            public found: boolean;

            /** SlgMapSearchResp target. */
            public target?: (simplegoactor.client.ISlgMapObjBrief|null);

            /**
             * Creates a new SlgMapSearchResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgMapSearchResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgMapSearchResp): simplegoactor.client.SlgMapSearchResp;

            /**
             * Encodes the specified SlgMapSearchResp message. Does not implicitly {@link simplegoactor.client.SlgMapSearchResp.verify|verify} messages.
             * @param message SlgMapSearchResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgMapSearchResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgMapSearchResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgMapSearchResp.verify|verify} messages.
             * @param message SlgMapSearchResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgMapSearchResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgMapSearchResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgMapSearchResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgMapSearchResp;

            /**
             * Decodes a SlgMapSearchResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgMapSearchResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgMapSearchResp;

            /**
             * Verifies a SlgMapSearchResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgMapSearchResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgMapSearchResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgMapSearchResp;

            /**
             * Creates a plain object from a SlgMapSearchResp message. Also converts values to other types if specified.
             * @param message SlgMapSearchResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgMapSearchResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgMapSearchResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgMapSearchResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgMarchCreateReq. */
        interface ISlgMarchCreateReq {

            /** SlgMarchCreateReq march_type */
            march_type?: (simplegoactor.client.SlgMarchType|null);

            /** SlgMarchCreateReq target_x */
            target_x?: (number|null);

            /** SlgMarchCreateReq target_y */
            target_y?: (number|null);

            /** SlgMarchCreateReq target_obj_id */
            target_obj_id?: (number|Long|null);

            /** SlgMarchCreateReq target_troop_id */
            target_troop_id?: (number|Long|null);

            /** SlgMarchCreateReq rally_id */
            rally_id?: (number|Long|null);

            /** SlgMarchCreateReq hero_ids */
            hero_ids?: (number[]|null);

            /** SlgMarchCreateReq unit_id_2_count_map */
            unit_id_2_count_map?: ({ [k: string]: number }|null);

            /** SlgMarchCreateReq trade_res_map */
            trade_res_map?: ({ [k: string]: (number|Long) }|null);
        }

        /** Represents a SlgMarchCreateReq. */
        class SlgMarchCreateReq implements ISlgMarchCreateReq {

            /**
             * Constructs a new SlgMarchCreateReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgMarchCreateReq);

            /** SlgMarchCreateReq march_type. */
            public march_type: simplegoactor.client.SlgMarchType;

            /** SlgMarchCreateReq target_x. */
            public target_x: number;

            /** SlgMarchCreateReq target_y. */
            public target_y: number;

            /** SlgMarchCreateReq target_obj_id. */
            public target_obj_id: (number|Long);

            /** SlgMarchCreateReq target_troop_id. */
            public target_troop_id: (number|Long);

            /** SlgMarchCreateReq rally_id. */
            public rally_id: (number|Long);

            /** SlgMarchCreateReq hero_ids. */
            public hero_ids: number[];

            /** SlgMarchCreateReq unit_id_2_count_map. */
            public unit_id_2_count_map: { [k: string]: number };

            /** SlgMarchCreateReq trade_res_map. */
            public trade_res_map: { [k: string]: (number|Long) };

            /**
             * Creates a new SlgMarchCreateReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgMarchCreateReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgMarchCreateReq): simplegoactor.client.SlgMarchCreateReq;

            /**
             * Encodes the specified SlgMarchCreateReq message. Does not implicitly {@link simplegoactor.client.SlgMarchCreateReq.verify|verify} messages.
             * @param message SlgMarchCreateReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgMarchCreateReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgMarchCreateReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgMarchCreateReq.verify|verify} messages.
             * @param message SlgMarchCreateReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgMarchCreateReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgMarchCreateReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgMarchCreateReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgMarchCreateReq;

            /**
             * Decodes a SlgMarchCreateReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgMarchCreateReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgMarchCreateReq;

            /**
             * Verifies a SlgMarchCreateReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgMarchCreateReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgMarchCreateReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgMarchCreateReq;

            /**
             * Creates a plain object from a SlgMarchCreateReq message. Also converts values to other types if specified.
             * @param message SlgMarchCreateReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgMarchCreateReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgMarchCreateReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgMarchCreateReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgMarchCreateResp. */
        interface ISlgMarchCreateResp {

            /** SlgMarchCreateResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgMarchCreateResp troop */
            troop?: (simplegoactor.client.ISlgTroopBrief|null);
        }

        /** Represents a SlgMarchCreateResp. */
        class SlgMarchCreateResp implements ISlgMarchCreateResp {

            /**
             * Constructs a new SlgMarchCreateResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgMarchCreateResp);

            /** SlgMarchCreateResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgMarchCreateResp troop. */
            public troop?: (simplegoactor.client.ISlgTroopBrief|null);

            /**
             * Creates a new SlgMarchCreateResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgMarchCreateResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgMarchCreateResp): simplegoactor.client.SlgMarchCreateResp;

            /**
             * Encodes the specified SlgMarchCreateResp message. Does not implicitly {@link simplegoactor.client.SlgMarchCreateResp.verify|verify} messages.
             * @param message SlgMarchCreateResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgMarchCreateResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgMarchCreateResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgMarchCreateResp.verify|verify} messages.
             * @param message SlgMarchCreateResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgMarchCreateResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgMarchCreateResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgMarchCreateResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgMarchCreateResp;

            /**
             * Decodes a SlgMarchCreateResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgMarchCreateResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgMarchCreateResp;

            /**
             * Verifies a SlgMarchCreateResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgMarchCreateResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgMarchCreateResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgMarchCreateResp;

            /**
             * Creates a plain object from a SlgMarchCreateResp message. Also converts values to other types if specified.
             * @param message SlgMarchCreateResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgMarchCreateResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgMarchCreateResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgMarchCreateResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgMarchRedirectReq. */
        interface ISlgMarchRedirectReq {

            /** SlgMarchRedirectReq troop_id */
            troop_id?: (number|Long|null);

            /** SlgMarchRedirectReq target_x */
            target_x?: (number|null);

            /** SlgMarchRedirectReq target_y */
            target_y?: (number|null);

            /** SlgMarchRedirectReq target_obj_id */
            target_obj_id?: (number|Long|null);

            /** SlgMarchRedirectReq target_troop_id */
            target_troop_id?: (number|Long|null);

            /** SlgMarchRedirectReq camp_on_arrive */
            camp_on_arrive?: (boolean|null);
        }

        /** Represents a SlgMarchRedirectReq. */
        class SlgMarchRedirectReq implements ISlgMarchRedirectReq {

            /**
             * Constructs a new SlgMarchRedirectReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgMarchRedirectReq);

            /** SlgMarchRedirectReq troop_id. */
            public troop_id: (number|Long);

            /** SlgMarchRedirectReq target_x. */
            public target_x: number;

            /** SlgMarchRedirectReq target_y. */
            public target_y: number;

            /** SlgMarchRedirectReq target_obj_id. */
            public target_obj_id: (number|Long);

            /** SlgMarchRedirectReq target_troop_id. */
            public target_troop_id: (number|Long);

            /** SlgMarchRedirectReq camp_on_arrive. */
            public camp_on_arrive: boolean;

            /**
             * Creates a new SlgMarchRedirectReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgMarchRedirectReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgMarchRedirectReq): simplegoactor.client.SlgMarchRedirectReq;

            /**
             * Encodes the specified SlgMarchRedirectReq message. Does not implicitly {@link simplegoactor.client.SlgMarchRedirectReq.verify|verify} messages.
             * @param message SlgMarchRedirectReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgMarchRedirectReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgMarchRedirectReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgMarchRedirectReq.verify|verify} messages.
             * @param message SlgMarchRedirectReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgMarchRedirectReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgMarchRedirectReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgMarchRedirectReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgMarchRedirectReq;

            /**
             * Decodes a SlgMarchRedirectReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgMarchRedirectReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgMarchRedirectReq;

            /**
             * Verifies a SlgMarchRedirectReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgMarchRedirectReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgMarchRedirectReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgMarchRedirectReq;

            /**
             * Creates a plain object from a SlgMarchRedirectReq message. Also converts values to other types if specified.
             * @param message SlgMarchRedirectReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgMarchRedirectReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgMarchRedirectReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgMarchRedirectReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgMarchRedirectResp. */
        interface ISlgMarchRedirectResp {

            /** SlgMarchRedirectResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgMarchRedirectResp troop */
            troop?: (simplegoactor.client.ISlgTroopBrief|null);
        }

        /** Represents a SlgMarchRedirectResp. */
        class SlgMarchRedirectResp implements ISlgMarchRedirectResp {

            /**
             * Constructs a new SlgMarchRedirectResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgMarchRedirectResp);

            /** SlgMarchRedirectResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgMarchRedirectResp troop. */
            public troop?: (simplegoactor.client.ISlgTroopBrief|null);

            /**
             * Creates a new SlgMarchRedirectResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgMarchRedirectResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgMarchRedirectResp): simplegoactor.client.SlgMarchRedirectResp;

            /**
             * Encodes the specified SlgMarchRedirectResp message. Does not implicitly {@link simplegoactor.client.SlgMarchRedirectResp.verify|verify} messages.
             * @param message SlgMarchRedirectResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgMarchRedirectResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgMarchRedirectResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgMarchRedirectResp.verify|verify} messages.
             * @param message SlgMarchRedirectResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgMarchRedirectResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgMarchRedirectResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgMarchRedirectResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgMarchRedirectResp;

            /**
             * Decodes a SlgMarchRedirectResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgMarchRedirectResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgMarchRedirectResp;

            /**
             * Verifies a SlgMarchRedirectResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgMarchRedirectResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgMarchRedirectResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgMarchRedirectResp;

            /**
             * Creates a plain object from a SlgMarchRedirectResp message. Also converts values to other types if specified.
             * @param message SlgMarchRedirectResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgMarchRedirectResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgMarchRedirectResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgMarchRedirectResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgMarchSpeedupReq. */
        interface ISlgMarchSpeedupReq {

            /** SlgMarchSpeedupReq troop_id */
            troop_id?: (number|Long|null);

            /** SlgMarchSpeedupReq item_id */
            item_id?: (number|null);
        }

        /** Represents a SlgMarchSpeedupReq. */
        class SlgMarchSpeedupReq implements ISlgMarchSpeedupReq {

            /**
             * Constructs a new SlgMarchSpeedupReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgMarchSpeedupReq);

            /** SlgMarchSpeedupReq troop_id. */
            public troop_id: (number|Long);

            /** SlgMarchSpeedupReq item_id. */
            public item_id: number;

            /**
             * Creates a new SlgMarchSpeedupReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgMarchSpeedupReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgMarchSpeedupReq): simplegoactor.client.SlgMarchSpeedupReq;

            /**
             * Encodes the specified SlgMarchSpeedupReq message. Does not implicitly {@link simplegoactor.client.SlgMarchSpeedupReq.verify|verify} messages.
             * @param message SlgMarchSpeedupReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgMarchSpeedupReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgMarchSpeedupReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgMarchSpeedupReq.verify|verify} messages.
             * @param message SlgMarchSpeedupReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgMarchSpeedupReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgMarchSpeedupReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgMarchSpeedupReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgMarchSpeedupReq;

            /**
             * Decodes a SlgMarchSpeedupReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgMarchSpeedupReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgMarchSpeedupReq;

            /**
             * Verifies a SlgMarchSpeedupReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgMarchSpeedupReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgMarchSpeedupReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgMarchSpeedupReq;

            /**
             * Creates a plain object from a SlgMarchSpeedupReq message. Also converts values to other types if specified.
             * @param message SlgMarchSpeedupReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgMarchSpeedupReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgMarchSpeedupReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgMarchSpeedupReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgMarchSpeedupResp. */
        interface ISlgMarchSpeedupResp {

            /** SlgMarchSpeedupResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgMarchSpeedupResp troop */
            troop?: (simplegoactor.client.ISlgTroopBrief|null);
        }

        /** Represents a SlgMarchSpeedupResp. */
        class SlgMarchSpeedupResp implements ISlgMarchSpeedupResp {

            /**
             * Constructs a new SlgMarchSpeedupResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgMarchSpeedupResp);

            /** SlgMarchSpeedupResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgMarchSpeedupResp troop. */
            public troop?: (simplegoactor.client.ISlgTroopBrief|null);

            /**
             * Creates a new SlgMarchSpeedupResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgMarchSpeedupResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgMarchSpeedupResp): simplegoactor.client.SlgMarchSpeedupResp;

            /**
             * Encodes the specified SlgMarchSpeedupResp message. Does not implicitly {@link simplegoactor.client.SlgMarchSpeedupResp.verify|verify} messages.
             * @param message SlgMarchSpeedupResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgMarchSpeedupResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgMarchSpeedupResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgMarchSpeedupResp.verify|verify} messages.
             * @param message SlgMarchSpeedupResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgMarchSpeedupResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgMarchSpeedupResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgMarchSpeedupResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgMarchSpeedupResp;

            /**
             * Decodes a SlgMarchSpeedupResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgMarchSpeedupResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgMarchSpeedupResp;

            /**
             * Verifies a SlgMarchSpeedupResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgMarchSpeedupResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgMarchSpeedupResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgMarchSpeedupResp;

            /**
             * Creates a plain object from a SlgMarchSpeedupResp message. Also converts values to other types if specified.
             * @param message SlgMarchSpeedupResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgMarchSpeedupResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgMarchSpeedupResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgMarchSpeedupResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgMarchRecallReq. */
        interface ISlgMarchRecallReq {

            /** SlgMarchRecallReq troop_id */
            troop_id?: (number|Long|null);
        }

        /** Represents a SlgMarchRecallReq. */
        class SlgMarchRecallReq implements ISlgMarchRecallReq {

            /**
             * Constructs a new SlgMarchRecallReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgMarchRecallReq);

            /** SlgMarchRecallReq troop_id. */
            public troop_id: (number|Long);

            /**
             * Creates a new SlgMarchRecallReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgMarchRecallReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgMarchRecallReq): simplegoactor.client.SlgMarchRecallReq;

            /**
             * Encodes the specified SlgMarchRecallReq message. Does not implicitly {@link simplegoactor.client.SlgMarchRecallReq.verify|verify} messages.
             * @param message SlgMarchRecallReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgMarchRecallReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgMarchRecallReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgMarchRecallReq.verify|verify} messages.
             * @param message SlgMarchRecallReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgMarchRecallReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgMarchRecallReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgMarchRecallReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgMarchRecallReq;

            /**
             * Decodes a SlgMarchRecallReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgMarchRecallReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgMarchRecallReq;

            /**
             * Verifies a SlgMarchRecallReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgMarchRecallReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgMarchRecallReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgMarchRecallReq;

            /**
             * Creates a plain object from a SlgMarchRecallReq message. Also converts values to other types if specified.
             * @param message SlgMarchRecallReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgMarchRecallReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgMarchRecallReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgMarchRecallReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgMarchRecallResp. */
        interface ISlgMarchRecallResp {

            /** SlgMarchRecallResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgMarchRecallResp troop */
            troop?: (simplegoactor.client.ISlgTroopBrief|null);
        }

        /** Represents a SlgMarchRecallResp. */
        class SlgMarchRecallResp implements ISlgMarchRecallResp {

            /**
             * Constructs a new SlgMarchRecallResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgMarchRecallResp);

            /** SlgMarchRecallResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgMarchRecallResp troop. */
            public troop?: (simplegoactor.client.ISlgTroopBrief|null);

            /**
             * Creates a new SlgMarchRecallResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgMarchRecallResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgMarchRecallResp): simplegoactor.client.SlgMarchRecallResp;

            /**
             * Encodes the specified SlgMarchRecallResp message. Does not implicitly {@link simplegoactor.client.SlgMarchRecallResp.verify|verify} messages.
             * @param message SlgMarchRecallResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgMarchRecallResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgMarchRecallResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgMarchRecallResp.verify|verify} messages.
             * @param message SlgMarchRecallResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgMarchRecallResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgMarchRecallResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgMarchRecallResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgMarchRecallResp;

            /**
             * Decodes a SlgMarchRecallResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgMarchRecallResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgMarchRecallResp;

            /**
             * Verifies a SlgMarchRecallResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgMarchRecallResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgMarchRecallResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgMarchRecallResp;

            /**
             * Creates a plain object from a SlgMarchRecallResp message. Also converts values to other types if specified.
             * @param message SlgMarchRecallResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgMarchRecallResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgMarchRecallResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgMarchRecallResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgScoutReq. */
        interface ISlgScoutReq {

            /** SlgScoutReq target_obj_id */
            target_obj_id?: (number|Long|null);

            /** SlgScoutReq target_x */
            target_x?: (number|null);

            /** SlgScoutReq target_y */
            target_y?: (number|null);
        }

        /** Represents a SlgScoutReq. */
        class SlgScoutReq implements ISlgScoutReq {

            /**
             * Constructs a new SlgScoutReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgScoutReq);

            /** SlgScoutReq target_obj_id. */
            public target_obj_id: (number|Long);

            /** SlgScoutReq target_x. */
            public target_x: number;

            /** SlgScoutReq target_y. */
            public target_y: number;

            /**
             * Creates a new SlgScoutReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgScoutReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgScoutReq): simplegoactor.client.SlgScoutReq;

            /**
             * Encodes the specified SlgScoutReq message. Does not implicitly {@link simplegoactor.client.SlgScoutReq.verify|verify} messages.
             * @param message SlgScoutReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgScoutReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgScoutReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgScoutReq.verify|verify} messages.
             * @param message SlgScoutReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgScoutReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgScoutReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgScoutReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgScoutReq;

            /**
             * Decodes a SlgScoutReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgScoutReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgScoutReq;

            /**
             * Verifies a SlgScoutReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgScoutReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgScoutReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgScoutReq;

            /**
             * Creates a plain object from a SlgScoutReq message. Also converts values to other types if specified.
             * @param message SlgScoutReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgScoutReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgScoutReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgScoutReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgScoutResp. */
        interface ISlgScoutResp {

            /** SlgScoutResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgScoutResp troop */
            troop?: (simplegoactor.client.ISlgTroopBrief|null);
        }

        /** Represents a SlgScoutResp. */
        class SlgScoutResp implements ISlgScoutResp {

            /**
             * Constructs a new SlgScoutResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgScoutResp);

            /** SlgScoutResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgScoutResp troop. */
            public troop?: (simplegoactor.client.ISlgTroopBrief|null);

            /**
             * Creates a new SlgScoutResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgScoutResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgScoutResp): simplegoactor.client.SlgScoutResp;

            /**
             * Encodes the specified SlgScoutResp message. Does not implicitly {@link simplegoactor.client.SlgScoutResp.verify|verify} messages.
             * @param message SlgScoutResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgScoutResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgScoutResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgScoutResp.verify|verify} messages.
             * @param message SlgScoutResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgScoutResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgScoutResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgScoutResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgScoutResp;

            /**
             * Decodes a SlgScoutResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgScoutResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgScoutResp;

            /**
             * Verifies a SlgScoutResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgScoutResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgScoutResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgScoutResp;

            /**
             * Creates a plain object from a SlgScoutResp message. Also converts values to other types if specified.
             * @param message SlgScoutResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgScoutResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgScoutResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgScoutResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgCityRelocateReq. */
        interface ISlgCityRelocateReq {

            /** SlgCityRelocateReq relocate_mode */
            relocate_mode?: (number|null);

            /** SlgCityRelocateReq target_x */
            target_x?: (number|null);

            /** SlgCityRelocateReq target_y */
            target_y?: (number|null);
        }

        /** Represents a SlgCityRelocateReq. */
        class SlgCityRelocateReq implements ISlgCityRelocateReq {

            /**
             * Constructs a new SlgCityRelocateReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgCityRelocateReq);

            /** SlgCityRelocateReq relocate_mode. */
            public relocate_mode: number;

            /** SlgCityRelocateReq target_x. */
            public target_x: number;

            /** SlgCityRelocateReq target_y. */
            public target_y: number;

            /**
             * Creates a new SlgCityRelocateReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgCityRelocateReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgCityRelocateReq): simplegoactor.client.SlgCityRelocateReq;

            /**
             * Encodes the specified SlgCityRelocateReq message. Does not implicitly {@link simplegoactor.client.SlgCityRelocateReq.verify|verify} messages.
             * @param message SlgCityRelocateReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgCityRelocateReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgCityRelocateReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgCityRelocateReq.verify|verify} messages.
             * @param message SlgCityRelocateReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgCityRelocateReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgCityRelocateReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgCityRelocateReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgCityRelocateReq;

            /**
             * Decodes a SlgCityRelocateReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgCityRelocateReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgCityRelocateReq;

            /**
             * Verifies a SlgCityRelocateReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgCityRelocateReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgCityRelocateReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgCityRelocateReq;

            /**
             * Creates a plain object from a SlgCityRelocateReq message. Also converts values to other types if specified.
             * @param message SlgCityRelocateReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgCityRelocateReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgCityRelocateReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgCityRelocateReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgCityRelocateResp. */
        interface ISlgCityRelocateResp {

            /** SlgCityRelocateResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgCityRelocateResp new_x */
            new_x?: (number|null);

            /** SlgCityRelocateResp new_y */
            new_y?: (number|null);
        }

        /** Represents a SlgCityRelocateResp. */
        class SlgCityRelocateResp implements ISlgCityRelocateResp {

            /**
             * Constructs a new SlgCityRelocateResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgCityRelocateResp);

            /** SlgCityRelocateResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgCityRelocateResp new_x. */
            public new_x: number;

            /** SlgCityRelocateResp new_y. */
            public new_y: number;

            /**
             * Creates a new SlgCityRelocateResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgCityRelocateResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgCityRelocateResp): simplegoactor.client.SlgCityRelocateResp;

            /**
             * Encodes the specified SlgCityRelocateResp message. Does not implicitly {@link simplegoactor.client.SlgCityRelocateResp.verify|verify} messages.
             * @param message SlgCityRelocateResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgCityRelocateResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgCityRelocateResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgCityRelocateResp.verify|verify} messages.
             * @param message SlgCityRelocateResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgCityRelocateResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgCityRelocateResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgCityRelocateResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgCityRelocateResp;

            /**
             * Decodes a SlgCityRelocateResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgCityRelocateResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgCityRelocateResp;

            /**
             * Verifies a SlgCityRelocateResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgCityRelocateResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgCityRelocateResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgCityRelocateResp;

            /**
             * Creates a plain object from a SlgCityRelocateResp message. Also converts values to other types if specified.
             * @param message SlgCityRelocateResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgCityRelocateResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgCityRelocateResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgCityRelocateResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgPeaceShieldReq. */
        interface ISlgPeaceShieldReq {

            /** SlgPeaceShieldReq item_id */
            item_id?: (number|null);
        }

        /** Represents a SlgPeaceShieldReq. */
        class SlgPeaceShieldReq implements ISlgPeaceShieldReq {

            /**
             * Constructs a new SlgPeaceShieldReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgPeaceShieldReq);

            /** SlgPeaceShieldReq item_id. */
            public item_id: number;

            /**
             * Creates a new SlgPeaceShieldReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgPeaceShieldReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgPeaceShieldReq): simplegoactor.client.SlgPeaceShieldReq;

            /**
             * Encodes the specified SlgPeaceShieldReq message. Does not implicitly {@link simplegoactor.client.SlgPeaceShieldReq.verify|verify} messages.
             * @param message SlgPeaceShieldReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgPeaceShieldReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgPeaceShieldReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgPeaceShieldReq.verify|verify} messages.
             * @param message SlgPeaceShieldReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgPeaceShieldReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgPeaceShieldReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgPeaceShieldReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgPeaceShieldReq;

            /**
             * Decodes a SlgPeaceShieldReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgPeaceShieldReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgPeaceShieldReq;

            /**
             * Verifies a SlgPeaceShieldReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgPeaceShieldReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgPeaceShieldReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgPeaceShieldReq;

            /**
             * Creates a plain object from a SlgPeaceShieldReq message. Also converts values to other types if specified.
             * @param message SlgPeaceShieldReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgPeaceShieldReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgPeaceShieldReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgPeaceShieldReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgPeaceShieldResp. */
        interface ISlgPeaceShieldResp {

            /** SlgPeaceShieldResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgPeaceShieldResp shield_end_ms */
            shield_end_ms?: (number|Long|null);
        }

        /** Represents a SlgPeaceShieldResp. */
        class SlgPeaceShieldResp implements ISlgPeaceShieldResp {

            /**
             * Constructs a new SlgPeaceShieldResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgPeaceShieldResp);

            /** SlgPeaceShieldResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgPeaceShieldResp shield_end_ms. */
            public shield_end_ms: (number|Long);

            /**
             * Creates a new SlgPeaceShieldResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgPeaceShieldResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgPeaceShieldResp): simplegoactor.client.SlgPeaceShieldResp;

            /**
             * Encodes the specified SlgPeaceShieldResp message. Does not implicitly {@link simplegoactor.client.SlgPeaceShieldResp.verify|verify} messages.
             * @param message SlgPeaceShieldResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgPeaceShieldResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgPeaceShieldResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgPeaceShieldResp.verify|verify} messages.
             * @param message SlgPeaceShieldResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgPeaceShieldResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgPeaceShieldResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgPeaceShieldResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgPeaceShieldResp;

            /**
             * Decodes a SlgPeaceShieldResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgPeaceShieldResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgPeaceShieldResp;

            /**
             * Verifies a SlgPeaceShieldResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgPeaceShieldResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgPeaceShieldResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgPeaceShieldResp;

            /**
             * Creates a plain object from a SlgPeaceShieldResp message. Also converts values to other types if specified.
             * @param message SlgPeaceShieldResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgPeaceShieldResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgPeaceShieldResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgPeaceShieldResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgBookmarkOpReq. */
        interface ISlgBookmarkOpReq {

            /** SlgBookmarkOpReq op */
            op?: (number|null);

            /** SlgBookmarkOpReq id */
            id?: (string|null);

            /** SlgBookmarkOpReq label */
            label?: (string|null);

            /** SlgBookmarkOpReq server_id */
            server_id?: (number|null);

            /** SlgBookmarkOpReq x */
            x?: (number|null);

            /** SlgBookmarkOpReq y */
            y?: (number|null);

            /** SlgBookmarkOpReq tag */
            tag?: (number|null);
        }

        /** Represents a SlgBookmarkOpReq. */
        class SlgBookmarkOpReq implements ISlgBookmarkOpReq {

            /**
             * Constructs a new SlgBookmarkOpReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgBookmarkOpReq);

            /** SlgBookmarkOpReq op. */
            public op: number;

            /** SlgBookmarkOpReq id. */
            public id: string;

            /** SlgBookmarkOpReq label. */
            public label: string;

            /** SlgBookmarkOpReq server_id. */
            public server_id: number;

            /** SlgBookmarkOpReq x. */
            public x: number;

            /** SlgBookmarkOpReq y. */
            public y: number;

            /** SlgBookmarkOpReq tag. */
            public tag: number;

            /**
             * Creates a new SlgBookmarkOpReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgBookmarkOpReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgBookmarkOpReq): simplegoactor.client.SlgBookmarkOpReq;

            /**
             * Encodes the specified SlgBookmarkOpReq message. Does not implicitly {@link simplegoactor.client.SlgBookmarkOpReq.verify|verify} messages.
             * @param message SlgBookmarkOpReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgBookmarkOpReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgBookmarkOpReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgBookmarkOpReq.verify|verify} messages.
             * @param message SlgBookmarkOpReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgBookmarkOpReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgBookmarkOpReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgBookmarkOpReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgBookmarkOpReq;

            /**
             * Decodes a SlgBookmarkOpReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgBookmarkOpReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgBookmarkOpReq;

            /**
             * Verifies a SlgBookmarkOpReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgBookmarkOpReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgBookmarkOpReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgBookmarkOpReq;

            /**
             * Creates a plain object from a SlgBookmarkOpReq message. Also converts values to other types if specified.
             * @param message SlgBookmarkOpReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgBookmarkOpReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgBookmarkOpReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgBookmarkOpReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgBookmarkOpResp. */
        interface ISlgBookmarkOpResp {

            /** SlgBookmarkOpResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgBookmarkOpResp bookmarks */
            bookmarks?: (simplegoactor.client.ISlgBookmark[]|null);
        }

        /** Represents a SlgBookmarkOpResp. */
        class SlgBookmarkOpResp implements ISlgBookmarkOpResp {

            /**
             * Constructs a new SlgBookmarkOpResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgBookmarkOpResp);

            /** SlgBookmarkOpResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgBookmarkOpResp bookmarks. */
            public bookmarks: simplegoactor.client.ISlgBookmark[];

            /**
             * Creates a new SlgBookmarkOpResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgBookmarkOpResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgBookmarkOpResp): simplegoactor.client.SlgBookmarkOpResp;

            /**
             * Encodes the specified SlgBookmarkOpResp message. Does not implicitly {@link simplegoactor.client.SlgBookmarkOpResp.verify|verify} messages.
             * @param message SlgBookmarkOpResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgBookmarkOpResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgBookmarkOpResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgBookmarkOpResp.verify|verify} messages.
             * @param message SlgBookmarkOpResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgBookmarkOpResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgBookmarkOpResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgBookmarkOpResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgBookmarkOpResp;

            /**
             * Decodes a SlgBookmarkOpResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgBookmarkOpResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgBookmarkOpResp;

            /**
             * Verifies a SlgBookmarkOpResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgBookmarkOpResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgBookmarkOpResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgBookmarkOpResp;

            /**
             * Creates a plain object from a SlgBookmarkOpResp message. Also converts values to other types if specified.
             * @param message SlgBookmarkOpResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgBookmarkOpResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgBookmarkOpResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgBookmarkOpResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgRallyListReq. */
        interface ISlgRallyListReq {
        }

        /** Represents a SlgRallyListReq. */
        class SlgRallyListReq implements ISlgRallyListReq {

            /**
             * Constructs a new SlgRallyListReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgRallyListReq);

            /**
             * Creates a new SlgRallyListReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgRallyListReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgRallyListReq): simplegoactor.client.SlgRallyListReq;

            /**
             * Encodes the specified SlgRallyListReq message. Does not implicitly {@link simplegoactor.client.SlgRallyListReq.verify|verify} messages.
             * @param message SlgRallyListReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgRallyListReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgRallyListReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgRallyListReq.verify|verify} messages.
             * @param message SlgRallyListReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgRallyListReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgRallyListReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgRallyListReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgRallyListReq;

            /**
             * Decodes a SlgRallyListReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgRallyListReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgRallyListReq;

            /**
             * Verifies a SlgRallyListReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgRallyListReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgRallyListReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgRallyListReq;

            /**
             * Creates a plain object from a SlgRallyListReq message. Also converts values to other types if specified.
             * @param message SlgRallyListReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgRallyListReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgRallyListReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgRallyListReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgRallyListResp. */
        interface ISlgRallyListResp {

            /** SlgRallyListResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgRallyListResp rallies */
            rallies?: (simplegoactor.client.ISlgRallyInfo[]|null);
        }

        /** Represents a SlgRallyListResp. */
        class SlgRallyListResp implements ISlgRallyListResp {

            /**
             * Constructs a new SlgRallyListResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgRallyListResp);

            /** SlgRallyListResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgRallyListResp rallies. */
            public rallies: simplegoactor.client.ISlgRallyInfo[];

            /**
             * Creates a new SlgRallyListResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgRallyListResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgRallyListResp): simplegoactor.client.SlgRallyListResp;

            /**
             * Encodes the specified SlgRallyListResp message. Does not implicitly {@link simplegoactor.client.SlgRallyListResp.verify|verify} messages.
             * @param message SlgRallyListResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgRallyListResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgRallyListResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgRallyListResp.verify|verify} messages.
             * @param message SlgRallyListResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgRallyListResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgRallyListResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgRallyListResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgRallyListResp;

            /**
             * Decodes a SlgRallyListResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgRallyListResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgRallyListResp;

            /**
             * Verifies a SlgRallyListResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgRallyListResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgRallyListResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgRallyListResp;

            /**
             * Creates a plain object from a SlgRallyListResp message. Also converts values to other types if specified.
             * @param message SlgRallyListResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgRallyListResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgRallyListResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgRallyListResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgRallyCreateReq. */
        interface ISlgRallyCreateReq {

            /** SlgRallyCreateReq target_obj_id */
            target_obj_id?: (number|Long|null);

            /** SlgRallyCreateReq target_troop_id */
            target_troop_id?: (number|Long|null);

            /** SlgRallyCreateReq target_x */
            target_x?: (number|null);

            /** SlgRallyCreateReq target_y */
            target_y?: (number|null);

            /** SlgRallyCreateReq prepare_sec */
            prepare_sec?: (number|null);

            /** SlgRallyCreateReq hero_ids */
            hero_ids?: (number[]|null);

            /** SlgRallyCreateReq unit_id_2_count_map */
            unit_id_2_count_map?: ({ [k: string]: number }|null);
        }

        /** Represents a SlgRallyCreateReq. */
        class SlgRallyCreateReq implements ISlgRallyCreateReq {

            /**
             * Constructs a new SlgRallyCreateReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgRallyCreateReq);

            /** SlgRallyCreateReq target_obj_id. */
            public target_obj_id: (number|Long);

            /** SlgRallyCreateReq target_troop_id. */
            public target_troop_id: (number|Long);

            /** SlgRallyCreateReq target_x. */
            public target_x: number;

            /** SlgRallyCreateReq target_y. */
            public target_y: number;

            /** SlgRallyCreateReq prepare_sec. */
            public prepare_sec: number;

            /** SlgRallyCreateReq hero_ids. */
            public hero_ids: number[];

            /** SlgRallyCreateReq unit_id_2_count_map. */
            public unit_id_2_count_map: { [k: string]: number };

            /**
             * Creates a new SlgRallyCreateReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgRallyCreateReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgRallyCreateReq): simplegoactor.client.SlgRallyCreateReq;

            /**
             * Encodes the specified SlgRallyCreateReq message. Does not implicitly {@link simplegoactor.client.SlgRallyCreateReq.verify|verify} messages.
             * @param message SlgRallyCreateReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgRallyCreateReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgRallyCreateReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgRallyCreateReq.verify|verify} messages.
             * @param message SlgRallyCreateReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgRallyCreateReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgRallyCreateReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgRallyCreateReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgRallyCreateReq;

            /**
             * Decodes a SlgRallyCreateReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgRallyCreateReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgRallyCreateReq;

            /**
             * Verifies a SlgRallyCreateReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgRallyCreateReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgRallyCreateReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgRallyCreateReq;

            /**
             * Creates a plain object from a SlgRallyCreateReq message. Also converts values to other types if specified.
             * @param message SlgRallyCreateReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgRallyCreateReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgRallyCreateReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgRallyCreateReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgRallyCreateResp. */
        interface ISlgRallyCreateResp {

            /** SlgRallyCreateResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgRallyCreateResp rally */
            rally?: (simplegoactor.client.ISlgRallyInfo|null);
        }

        /** Represents a SlgRallyCreateResp. */
        class SlgRallyCreateResp implements ISlgRallyCreateResp {

            /**
             * Constructs a new SlgRallyCreateResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgRallyCreateResp);

            /** SlgRallyCreateResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgRallyCreateResp rally. */
            public rally?: (simplegoactor.client.ISlgRallyInfo|null);

            /**
             * Creates a new SlgRallyCreateResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgRallyCreateResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgRallyCreateResp): simplegoactor.client.SlgRallyCreateResp;

            /**
             * Encodes the specified SlgRallyCreateResp message. Does not implicitly {@link simplegoactor.client.SlgRallyCreateResp.verify|verify} messages.
             * @param message SlgRallyCreateResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgRallyCreateResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgRallyCreateResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgRallyCreateResp.verify|verify} messages.
             * @param message SlgRallyCreateResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgRallyCreateResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgRallyCreateResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgRallyCreateResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgRallyCreateResp;

            /**
             * Decodes a SlgRallyCreateResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgRallyCreateResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgRallyCreateResp;

            /**
             * Verifies a SlgRallyCreateResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgRallyCreateResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgRallyCreateResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgRallyCreateResp;

            /**
             * Creates a plain object from a SlgRallyCreateResp message. Also converts values to other types if specified.
             * @param message SlgRallyCreateResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgRallyCreateResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgRallyCreateResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgRallyCreateResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgRallyJoinReq. */
        interface ISlgRallyJoinReq {

            /** SlgRallyJoinReq rally_id */
            rally_id?: (number|Long|null);

            /** SlgRallyJoinReq hero_ids */
            hero_ids?: (number[]|null);

            /** SlgRallyJoinReq unit_id_2_count_map */
            unit_id_2_count_map?: ({ [k: string]: number }|null);
        }

        /** Represents a SlgRallyJoinReq. */
        class SlgRallyJoinReq implements ISlgRallyJoinReq {

            /**
             * Constructs a new SlgRallyJoinReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgRallyJoinReq);

            /** SlgRallyJoinReq rally_id. */
            public rally_id: (number|Long);

            /** SlgRallyJoinReq hero_ids. */
            public hero_ids: number[];

            /** SlgRallyJoinReq unit_id_2_count_map. */
            public unit_id_2_count_map: { [k: string]: number };

            /**
             * Creates a new SlgRallyJoinReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgRallyJoinReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgRallyJoinReq): simplegoactor.client.SlgRallyJoinReq;

            /**
             * Encodes the specified SlgRallyJoinReq message. Does not implicitly {@link simplegoactor.client.SlgRallyJoinReq.verify|verify} messages.
             * @param message SlgRallyJoinReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgRallyJoinReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgRallyJoinReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgRallyJoinReq.verify|verify} messages.
             * @param message SlgRallyJoinReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgRallyJoinReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgRallyJoinReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgRallyJoinReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgRallyJoinReq;

            /**
             * Decodes a SlgRallyJoinReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgRallyJoinReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgRallyJoinReq;

            /**
             * Verifies a SlgRallyJoinReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgRallyJoinReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgRallyJoinReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgRallyJoinReq;

            /**
             * Creates a plain object from a SlgRallyJoinReq message. Also converts values to other types if specified.
             * @param message SlgRallyJoinReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgRallyJoinReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgRallyJoinReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgRallyJoinReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgRallyJoinResp. */
        interface ISlgRallyJoinResp {

            /** SlgRallyJoinResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgRallyJoinResp rally */
            rally?: (simplegoactor.client.ISlgRallyInfo|null);
        }

        /** Represents a SlgRallyJoinResp. */
        class SlgRallyJoinResp implements ISlgRallyJoinResp {

            /**
             * Constructs a new SlgRallyJoinResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgRallyJoinResp);

            /** SlgRallyJoinResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgRallyJoinResp rally. */
            public rally?: (simplegoactor.client.ISlgRallyInfo|null);

            /**
             * Creates a new SlgRallyJoinResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgRallyJoinResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgRallyJoinResp): simplegoactor.client.SlgRallyJoinResp;

            /**
             * Encodes the specified SlgRallyJoinResp message. Does not implicitly {@link simplegoactor.client.SlgRallyJoinResp.verify|verify} messages.
             * @param message SlgRallyJoinResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgRallyJoinResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgRallyJoinResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgRallyJoinResp.verify|verify} messages.
             * @param message SlgRallyJoinResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgRallyJoinResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgRallyJoinResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgRallyJoinResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgRallyJoinResp;

            /**
             * Decodes a SlgRallyJoinResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgRallyJoinResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgRallyJoinResp;

            /**
             * Verifies a SlgRallyJoinResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgRallyJoinResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgRallyJoinResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgRallyJoinResp;

            /**
             * Creates a plain object from a SlgRallyJoinResp message. Also converts values to other types if specified.
             * @param message SlgRallyJoinResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgRallyJoinResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgRallyJoinResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgRallyJoinResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgRallyKickOrCancelReq. */
        interface ISlgRallyKickOrCancelReq {

            /** SlgRallyKickOrCancelReq rally_id */
            rally_id?: (number|Long|null);

            /** SlgRallyKickOrCancelReq cancel_all */
            cancel_all?: (boolean|null);

            /** SlgRallyKickOrCancelReq target_player_id */
            target_player_id?: (number|Long|null);
        }

        /** Represents a SlgRallyKickOrCancelReq. */
        class SlgRallyKickOrCancelReq implements ISlgRallyKickOrCancelReq {

            /**
             * Constructs a new SlgRallyKickOrCancelReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgRallyKickOrCancelReq);

            /** SlgRallyKickOrCancelReq rally_id. */
            public rally_id: (number|Long);

            /** SlgRallyKickOrCancelReq cancel_all. */
            public cancel_all: boolean;

            /** SlgRallyKickOrCancelReq target_player_id. */
            public target_player_id: (number|Long);

            /**
             * Creates a new SlgRallyKickOrCancelReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgRallyKickOrCancelReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgRallyKickOrCancelReq): simplegoactor.client.SlgRallyKickOrCancelReq;

            /**
             * Encodes the specified SlgRallyKickOrCancelReq message. Does not implicitly {@link simplegoactor.client.SlgRallyKickOrCancelReq.verify|verify} messages.
             * @param message SlgRallyKickOrCancelReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgRallyKickOrCancelReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgRallyKickOrCancelReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgRallyKickOrCancelReq.verify|verify} messages.
             * @param message SlgRallyKickOrCancelReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgRallyKickOrCancelReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgRallyKickOrCancelReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgRallyKickOrCancelReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgRallyKickOrCancelReq;

            /**
             * Decodes a SlgRallyKickOrCancelReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgRallyKickOrCancelReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgRallyKickOrCancelReq;

            /**
             * Verifies a SlgRallyKickOrCancelReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgRallyKickOrCancelReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgRallyKickOrCancelReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgRallyKickOrCancelReq;

            /**
             * Creates a plain object from a SlgRallyKickOrCancelReq message. Also converts values to other types if specified.
             * @param message SlgRallyKickOrCancelReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgRallyKickOrCancelReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgRallyKickOrCancelReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgRallyKickOrCancelReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgRallyKickOrCancelResp. */
        interface ISlgRallyKickOrCancelResp {

            /** SlgRallyKickOrCancelResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgRallyKickOrCancelResp rally */
            rally?: (simplegoactor.client.ISlgRallyInfo|null);
        }

        /** Represents a SlgRallyKickOrCancelResp. */
        class SlgRallyKickOrCancelResp implements ISlgRallyKickOrCancelResp {

            /**
             * Constructs a new SlgRallyKickOrCancelResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgRallyKickOrCancelResp);

            /** SlgRallyKickOrCancelResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgRallyKickOrCancelResp rally. */
            public rally?: (simplegoactor.client.ISlgRallyInfo|null);

            /**
             * Creates a new SlgRallyKickOrCancelResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgRallyKickOrCancelResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgRallyKickOrCancelResp): simplegoactor.client.SlgRallyKickOrCancelResp;

            /**
             * Encodes the specified SlgRallyKickOrCancelResp message. Does not implicitly {@link simplegoactor.client.SlgRallyKickOrCancelResp.verify|verify} messages.
             * @param message SlgRallyKickOrCancelResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgRallyKickOrCancelResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgRallyKickOrCancelResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgRallyKickOrCancelResp.verify|verify} messages.
             * @param message SlgRallyKickOrCancelResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgRallyKickOrCancelResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgRallyKickOrCancelResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgRallyKickOrCancelResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgRallyKickOrCancelResp;

            /**
             * Decodes a SlgRallyKickOrCancelResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgRallyKickOrCancelResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgRallyKickOrCancelResp;

            /**
             * Verifies a SlgRallyKickOrCancelResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgRallyKickOrCancelResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgRallyKickOrCancelResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgRallyKickOrCancelResp;

            /**
             * Creates a plain object from a SlgRallyKickOrCancelResp message. Also converts values to other types if specified.
             * @param message SlgRallyKickOrCancelResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgRallyKickOrCancelResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgRallyKickOrCancelResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgRallyKickOrCancelResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgWonderInfoReq. */
        interface ISlgWonderInfoReq {
        }

        /** Represents a SlgWonderInfoReq. */
        class SlgWonderInfoReq implements ISlgWonderInfoReq {

            /**
             * Constructs a new SlgWonderInfoReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgWonderInfoReq);

            /**
             * Creates a new SlgWonderInfoReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgWonderInfoReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgWonderInfoReq): simplegoactor.client.SlgWonderInfoReq;

            /**
             * Encodes the specified SlgWonderInfoReq message. Does not implicitly {@link simplegoactor.client.SlgWonderInfoReq.verify|verify} messages.
             * @param message SlgWonderInfoReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgWonderInfoReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgWonderInfoReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgWonderInfoReq.verify|verify} messages.
             * @param message SlgWonderInfoReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgWonderInfoReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgWonderInfoReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgWonderInfoReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgWonderInfoReq;

            /**
             * Decodes a SlgWonderInfoReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgWonderInfoReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgWonderInfoReq;

            /**
             * Verifies a SlgWonderInfoReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgWonderInfoReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgWonderInfoReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgWonderInfoReq;

            /**
             * Creates a plain object from a SlgWonderInfoReq message. Also converts values to other types if specified.
             * @param message SlgWonderInfoReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgWonderInfoReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgWonderInfoReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgWonderInfoReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgWonderInfoResp. */
        interface ISlgWonderInfoResp {

            /** SlgWonderInfoResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgWonderInfoResp server_id */
            server_id?: (number|null);

            /** SlgWonderInfoResp king_player_id */
            king_player_id?: (number|Long|null);

            /** SlgWonderInfoResp king_nickname */
            king_nickname?: (string|null);

            /** SlgWonderInfoResp king_alliance_id */
            king_alliance_id?: (number|Long|null);

            /** SlgWonderInfoResp king_alliance_name */
            king_alliance_name?: (string|null);

            /** SlgWonderInfoResp occupy_start_ms */
            occupy_start_ms?: (number|Long|null);

            /** SlgWonderInfoResp nodes */
            nodes?: (simplegoactor.client.ISlgStrategicNode[]|null);
        }

        /** Represents a SlgWonderInfoResp. */
        class SlgWonderInfoResp implements ISlgWonderInfoResp {

            /**
             * Constructs a new SlgWonderInfoResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgWonderInfoResp);

            /** SlgWonderInfoResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgWonderInfoResp server_id. */
            public server_id: number;

            /** SlgWonderInfoResp king_player_id. */
            public king_player_id: (number|Long);

            /** SlgWonderInfoResp king_nickname. */
            public king_nickname: string;

            /** SlgWonderInfoResp king_alliance_id. */
            public king_alliance_id: (number|Long);

            /** SlgWonderInfoResp king_alliance_name. */
            public king_alliance_name: string;

            /** SlgWonderInfoResp occupy_start_ms. */
            public occupy_start_ms: (number|Long);

            /** SlgWonderInfoResp nodes. */
            public nodes: simplegoactor.client.ISlgStrategicNode[];

            /**
             * Creates a new SlgWonderInfoResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgWonderInfoResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgWonderInfoResp): simplegoactor.client.SlgWonderInfoResp;

            /**
             * Encodes the specified SlgWonderInfoResp message. Does not implicitly {@link simplegoactor.client.SlgWonderInfoResp.verify|verify} messages.
             * @param message SlgWonderInfoResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgWonderInfoResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgWonderInfoResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgWonderInfoResp.verify|verify} messages.
             * @param message SlgWonderInfoResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgWonderInfoResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgWonderInfoResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgWonderInfoResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgWonderInfoResp;

            /**
             * Decodes a SlgWonderInfoResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgWonderInfoResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgWonderInfoResp;

            /**
             * Verifies a SlgWonderInfoResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgWonderInfoResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgWonderInfoResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgWonderInfoResp;

            /**
             * Creates a plain object from a SlgWonderInfoResp message. Also converts values to other types if specified.
             * @param message SlgWonderInfoResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgWonderInfoResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgWonderInfoResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgWonderInfoResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgMonsterSiegeStartReq. */
        interface ISlgMonsterSiegeStartReq {

            /** SlgMonsterSiegeStartReq wave_level */
            wave_level?: (number|null);
        }

        /** Represents a SlgMonsterSiegeStartReq. */
        class SlgMonsterSiegeStartReq implements ISlgMonsterSiegeStartReq {

            /**
             * Constructs a new SlgMonsterSiegeStartReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgMonsterSiegeStartReq);

            /** SlgMonsterSiegeStartReq wave_level. */
            public wave_level: number;

            /**
             * Creates a new SlgMonsterSiegeStartReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgMonsterSiegeStartReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgMonsterSiegeStartReq): simplegoactor.client.SlgMonsterSiegeStartReq;

            /**
             * Encodes the specified SlgMonsterSiegeStartReq message. Does not implicitly {@link simplegoactor.client.SlgMonsterSiegeStartReq.verify|verify} messages.
             * @param message SlgMonsterSiegeStartReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgMonsterSiegeStartReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgMonsterSiegeStartReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgMonsterSiegeStartReq.verify|verify} messages.
             * @param message SlgMonsterSiegeStartReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgMonsterSiegeStartReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgMonsterSiegeStartReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgMonsterSiegeStartReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgMonsterSiegeStartReq;

            /**
             * Decodes a SlgMonsterSiegeStartReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgMonsterSiegeStartReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgMonsterSiegeStartReq;

            /**
             * Verifies a SlgMonsterSiegeStartReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgMonsterSiegeStartReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgMonsterSiegeStartReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgMonsterSiegeStartReq;

            /**
             * Creates a plain object from a SlgMonsterSiegeStartReq message. Also converts values to other types if specified.
             * @param message SlgMonsterSiegeStartReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgMonsterSiegeStartReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgMonsterSiegeStartReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgMonsterSiegeStartReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgMonsterSiegeStartResp. */
        interface ISlgMonsterSiegeStartResp {

            /** SlgMonsterSiegeStartResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgMonsterSiegeStartResp siege_troop */
            siege_troop?: (simplegoactor.client.ISlgTroopBrief|null);
        }

        /** Represents a SlgMonsterSiegeStartResp. */
        class SlgMonsterSiegeStartResp implements ISlgMonsterSiegeStartResp {

            /**
             * Constructs a new SlgMonsterSiegeStartResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgMonsterSiegeStartResp);

            /** SlgMonsterSiegeStartResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgMonsterSiegeStartResp siege_troop. */
            public siege_troop?: (simplegoactor.client.ISlgTroopBrief|null);

            /**
             * Creates a new SlgMonsterSiegeStartResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgMonsterSiegeStartResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgMonsterSiegeStartResp): simplegoactor.client.SlgMonsterSiegeStartResp;

            /**
             * Encodes the specified SlgMonsterSiegeStartResp message. Does not implicitly {@link simplegoactor.client.SlgMonsterSiegeStartResp.verify|verify} messages.
             * @param message SlgMonsterSiegeStartResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgMonsterSiegeStartResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgMonsterSiegeStartResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgMonsterSiegeStartResp.verify|verify} messages.
             * @param message SlgMonsterSiegeStartResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgMonsterSiegeStartResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgMonsterSiegeStartResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgMonsterSiegeStartResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgMonsterSiegeStartResp;

            /**
             * Decodes a SlgMonsterSiegeStartResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgMonsterSiegeStartResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgMonsterSiegeStartResp;

            /**
             * Verifies a SlgMonsterSiegeStartResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgMonsterSiegeStartResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgMonsterSiegeStartResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgMonsterSiegeStartResp;

            /**
             * Creates a plain object from a SlgMonsterSiegeStartResp message. Also converts values to other types if specified.
             * @param message SlgMonsterSiegeStartResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgMonsterSiegeStartResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgMonsterSiegeStartResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgMonsterSiegeStartResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgViewportSnapshotPush. */
        interface ISlgViewportSnapshotPush {

            /** SlgViewportSnapshotPush server_id */
            server_id?: (number|null);

            /** SlgViewportSnapshotPush map_size */
            map_size?: (number|null);

            /** SlgViewportSnapshotPush objs */
            objs?: (simplegoactor.client.ISlgMapObjBrief[]|null);

            /** SlgViewportSnapshotPush troops */
            troops?: (simplegoactor.client.ISlgTroopBrief[]|null);

            /** SlgViewportSnapshotPush lines */
            lines?: (simplegoactor.client.ISlgMarchLine[]|null);

            /** SlgViewportSnapshotPush server_time_ms */
            server_time_ms?: (number|Long|null);
        }

        /** Represents a SlgViewportSnapshotPush. */
        class SlgViewportSnapshotPush implements ISlgViewportSnapshotPush {

            /**
             * Constructs a new SlgViewportSnapshotPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgViewportSnapshotPush);

            /** SlgViewportSnapshotPush server_id. */
            public server_id: number;

            /** SlgViewportSnapshotPush map_size. */
            public map_size: number;

            /** SlgViewportSnapshotPush objs. */
            public objs: simplegoactor.client.ISlgMapObjBrief[];

            /** SlgViewportSnapshotPush troops. */
            public troops: simplegoactor.client.ISlgTroopBrief[];

            /** SlgViewportSnapshotPush lines. */
            public lines: simplegoactor.client.ISlgMarchLine[];

            /** SlgViewportSnapshotPush server_time_ms. */
            public server_time_ms: (number|Long);

            /**
             * Creates a new SlgViewportSnapshotPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgViewportSnapshotPush instance
             */
            public static create(properties?: simplegoactor.client.ISlgViewportSnapshotPush): simplegoactor.client.SlgViewportSnapshotPush;

            /**
             * Encodes the specified SlgViewportSnapshotPush message. Does not implicitly {@link simplegoactor.client.SlgViewportSnapshotPush.verify|verify} messages.
             * @param message SlgViewportSnapshotPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgViewportSnapshotPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgViewportSnapshotPush message, length delimited. Does not implicitly {@link simplegoactor.client.SlgViewportSnapshotPush.verify|verify} messages.
             * @param message SlgViewportSnapshotPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgViewportSnapshotPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgViewportSnapshotPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgViewportSnapshotPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgViewportSnapshotPush;

            /**
             * Decodes a SlgViewportSnapshotPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgViewportSnapshotPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgViewportSnapshotPush;

            /**
             * Verifies a SlgViewportSnapshotPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgViewportSnapshotPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgViewportSnapshotPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgViewportSnapshotPush;

            /**
             * Creates a plain object from a SlgViewportSnapshotPush message. Also converts values to other types if specified.
             * @param message SlgViewportSnapshotPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgViewportSnapshotPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgViewportSnapshotPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgViewportSnapshotPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgMapDeltaPush. */
        interface ISlgMapDeltaPush {

            /** SlgMapDeltaPush server_id */
            server_id?: (number|null);

            /** SlgMapDeltaPush enter_objs */
            enter_objs?: (simplegoactor.client.ISlgMapObjBrief[]|null);

            /** SlgMapDeltaPush leave_obj_ids */
            leave_obj_ids?: ((number|Long)[]|null);

            /** SlgMapDeltaPush enter_troops */
            enter_troops?: (simplegoactor.client.ISlgTroopBrief[]|null);

            /** SlgMapDeltaPush leave_troop_ids */
            leave_troop_ids?: ((number|Long)[]|null);

            /** SlgMapDeltaPush enter_lines */
            enter_lines?: (simplegoactor.client.ISlgMarchLine[]|null);

            /** SlgMapDeltaPush leave_line_ids */
            leave_line_ids?: ((number|Long)[]|null);

            /** SlgMapDeltaPush server_time_ms */
            server_time_ms?: (number|Long|null);
        }

        /** Represents a SlgMapDeltaPush. */
        class SlgMapDeltaPush implements ISlgMapDeltaPush {

            /**
             * Constructs a new SlgMapDeltaPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgMapDeltaPush);

            /** SlgMapDeltaPush server_id. */
            public server_id: number;

            /** SlgMapDeltaPush enter_objs. */
            public enter_objs: simplegoactor.client.ISlgMapObjBrief[];

            /** SlgMapDeltaPush leave_obj_ids. */
            public leave_obj_ids: (number|Long)[];

            /** SlgMapDeltaPush enter_troops. */
            public enter_troops: simplegoactor.client.ISlgTroopBrief[];

            /** SlgMapDeltaPush leave_troop_ids. */
            public leave_troop_ids: (number|Long)[];

            /** SlgMapDeltaPush enter_lines. */
            public enter_lines: simplegoactor.client.ISlgMarchLine[];

            /** SlgMapDeltaPush leave_line_ids. */
            public leave_line_ids: (number|Long)[];

            /** SlgMapDeltaPush server_time_ms. */
            public server_time_ms: (number|Long);

            /**
             * Creates a new SlgMapDeltaPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgMapDeltaPush instance
             */
            public static create(properties?: simplegoactor.client.ISlgMapDeltaPush): simplegoactor.client.SlgMapDeltaPush;

            /**
             * Encodes the specified SlgMapDeltaPush message. Does not implicitly {@link simplegoactor.client.SlgMapDeltaPush.verify|verify} messages.
             * @param message SlgMapDeltaPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgMapDeltaPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgMapDeltaPush message, length delimited. Does not implicitly {@link simplegoactor.client.SlgMapDeltaPush.verify|verify} messages.
             * @param message SlgMapDeltaPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgMapDeltaPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgMapDeltaPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgMapDeltaPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgMapDeltaPush;

            /**
             * Decodes a SlgMapDeltaPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgMapDeltaPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgMapDeltaPush;

            /**
             * Verifies a SlgMapDeltaPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgMapDeltaPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgMapDeltaPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgMapDeltaPush;

            /**
             * Creates a plain object from a SlgMapDeltaPush message. Also converts values to other types if specified.
             * @param message SlgMapDeltaPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgMapDeltaPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgMapDeltaPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgMapDeltaPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgBattleFramePush. */
        interface ISlgBattleFramePush {

            /** SlgBattleFramePush server_id */
            server_id?: (number|null);

            /** SlgBattleFramePush battle_id */
            battle_id?: (number|Long|null);

            /** SlgBattleFramePush round */
            round?: (number|null);

            /** SlgBattleFramePush finished */
            finished?: (boolean|null);

            /** SlgBattleFramePush center_x */
            center_x?: (number|null);

            /** SlgBattleFramePush center_y */
            center_y?: (number|null);

            /** SlgBattleFramePush units */
            units?: (simplegoactor.client.ISlgBattleUnitFrame[]|null);

            /** SlgBattleFramePush events */
            events?: (simplegoactor.client.ISlgBattleEventFrame[]|null);
        }

        /** Represents a SlgBattleFramePush. */
        class SlgBattleFramePush implements ISlgBattleFramePush {

            /**
             * Constructs a new SlgBattleFramePush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgBattleFramePush);

            /** SlgBattleFramePush server_id. */
            public server_id: number;

            /** SlgBattleFramePush battle_id. */
            public battle_id: (number|Long);

            /** SlgBattleFramePush round. */
            public round: number;

            /** SlgBattleFramePush finished. */
            public finished: boolean;

            /** SlgBattleFramePush center_x. */
            public center_x: number;

            /** SlgBattleFramePush center_y. */
            public center_y: number;

            /** SlgBattleFramePush units. */
            public units: simplegoactor.client.ISlgBattleUnitFrame[];

            /** SlgBattleFramePush events. */
            public events: simplegoactor.client.ISlgBattleEventFrame[];

            /**
             * Creates a new SlgBattleFramePush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgBattleFramePush instance
             */
            public static create(properties?: simplegoactor.client.ISlgBattleFramePush): simplegoactor.client.SlgBattleFramePush;

            /**
             * Encodes the specified SlgBattleFramePush message. Does not implicitly {@link simplegoactor.client.SlgBattleFramePush.verify|verify} messages.
             * @param message SlgBattleFramePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgBattleFramePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgBattleFramePush message, length delimited. Does not implicitly {@link simplegoactor.client.SlgBattleFramePush.verify|verify} messages.
             * @param message SlgBattleFramePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgBattleFramePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgBattleFramePush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgBattleFramePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgBattleFramePush;

            /**
             * Decodes a SlgBattleFramePush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgBattleFramePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgBattleFramePush;

            /**
             * Verifies a SlgBattleFramePush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgBattleFramePush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgBattleFramePush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgBattleFramePush;

            /**
             * Creates a plain object from a SlgBattleFramePush message. Also converts values to other types if specified.
             * @param message SlgBattleFramePush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgBattleFramePush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgBattleFramePush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgBattleFramePush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgAttackWarnPush. */
        interface ISlgAttackWarnPush {

            /** SlgAttackWarnPush server_id */
            server_id?: (number|null);

            /** SlgAttackWarnPush attacker_troop_id */
            attacker_troop_id?: (number|Long|null);

            /** SlgAttackWarnPush attacker_name */
            attacker_name?: (string|null);

            /** SlgAttackWarnPush march_type */
            march_type?: (number|null);

            /** SlgAttackWarnPush target_x */
            target_x?: (number|null);

            /** SlgAttackWarnPush target_y */
            target_y?: (number|null);

            /** SlgAttackWarnPush arrive_time_ms */
            arrive_time_ms?: (number|Long|null);

            /** SlgAttackWarnPush active */
            active?: (boolean|null);
        }

        /** Represents a SlgAttackWarnPush. */
        class SlgAttackWarnPush implements ISlgAttackWarnPush {

            /**
             * Constructs a new SlgAttackWarnPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgAttackWarnPush);

            /** SlgAttackWarnPush server_id. */
            public server_id: number;

            /** SlgAttackWarnPush attacker_troop_id. */
            public attacker_troop_id: (number|Long);

            /** SlgAttackWarnPush attacker_name. */
            public attacker_name: string;

            /** SlgAttackWarnPush march_type. */
            public march_type: number;

            /** SlgAttackWarnPush target_x. */
            public target_x: number;

            /** SlgAttackWarnPush target_y. */
            public target_y: number;

            /** SlgAttackWarnPush arrive_time_ms. */
            public arrive_time_ms: (number|Long);

            /** SlgAttackWarnPush active. */
            public active: boolean;

            /**
             * Creates a new SlgAttackWarnPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgAttackWarnPush instance
             */
            public static create(properties?: simplegoactor.client.ISlgAttackWarnPush): simplegoactor.client.SlgAttackWarnPush;

            /**
             * Encodes the specified SlgAttackWarnPush message. Does not implicitly {@link simplegoactor.client.SlgAttackWarnPush.verify|verify} messages.
             * @param message SlgAttackWarnPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgAttackWarnPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgAttackWarnPush message, length delimited. Does not implicitly {@link simplegoactor.client.SlgAttackWarnPush.verify|verify} messages.
             * @param message SlgAttackWarnPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgAttackWarnPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgAttackWarnPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgAttackWarnPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgAttackWarnPush;

            /**
             * Decodes a SlgAttackWarnPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgAttackWarnPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgAttackWarnPush;

            /**
             * Verifies a SlgAttackWarnPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgAttackWarnPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgAttackWarnPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgAttackWarnPush;

            /**
             * Creates a plain object from a SlgAttackWarnPush message. Also converts values to other types if specified.
             * @param message SlgAttackWarnPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgAttackWarnPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgAttackWarnPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgAttackWarnPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgMacroMapPush. */
        interface ISlgMacroMapPush {

            /** SlgMacroMapPush server_id */
            server_id?: (number|null);

            /** SlgMacroMapPush territories */
            territories?: (simplegoactor.client.ISlgMacroTerritory[]|null);

            /** SlgMacroMapPush hotspots */
            hotspots?: (simplegoactor.client.ISlgMacroHotspot[]|null);

            /** SlgMacroMapPush server_time_ms */
            server_time_ms?: (number|Long|null);
        }

        /** Represents a SlgMacroMapPush. */
        class SlgMacroMapPush implements ISlgMacroMapPush {

            /**
             * Constructs a new SlgMacroMapPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgMacroMapPush);

            /** SlgMacroMapPush server_id. */
            public server_id: number;

            /** SlgMacroMapPush territories. */
            public territories: simplegoactor.client.ISlgMacroTerritory[];

            /** SlgMacroMapPush hotspots. */
            public hotspots: simplegoactor.client.ISlgMacroHotspot[];

            /** SlgMacroMapPush server_time_ms. */
            public server_time_ms: (number|Long);

            /**
             * Creates a new SlgMacroMapPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgMacroMapPush instance
             */
            public static create(properties?: simplegoactor.client.ISlgMacroMapPush): simplegoactor.client.SlgMacroMapPush;

            /**
             * Encodes the specified SlgMacroMapPush message. Does not implicitly {@link simplegoactor.client.SlgMacroMapPush.verify|verify} messages.
             * @param message SlgMacroMapPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgMacroMapPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgMacroMapPush message, length delimited. Does not implicitly {@link simplegoactor.client.SlgMacroMapPush.verify|verify} messages.
             * @param message SlgMacroMapPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgMacroMapPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgMacroMapPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgMacroMapPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgMacroMapPush;

            /**
             * Decodes a SlgMacroMapPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgMacroMapPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgMacroMapPush;

            /**
             * Verifies a SlgMacroMapPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgMacroMapPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgMacroMapPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgMacroMapPush;

            /**
             * Creates a plain object from a SlgMacroMapPush message. Also converts values to other types if specified.
             * @param message SlgMacroMapPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgMacroMapPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgMacroMapPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgMacroMapPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** SlgMapObjType enum. */
        enum SlgMapObjType {
            SLG_MAP_OBJ_UNKNOWN = 0,
            SLG_MAP_OBJ_CITY = 1,
            SLG_MAP_OBJ_FARM_NODE = 2,
            SLG_MAP_OBJ_WOOD_NODE = 3,
            SLG_MAP_OBJ_STONE_NODE = 4,
            SLG_MAP_OBJ_GOLD_NODE = 5,
            SLG_MAP_OBJ_MONSTER = 6,
            SLG_MAP_OBJ_ELITE_BOSS = 7,
            SLG_MAP_OBJ_ALLIANCE_FLAG = 8,
            SLG_MAP_OBJ_ALLIANCE_FORT = 9,
            SLG_MAP_OBJ_PASS_GATE = 10,
            SLG_MAP_OBJ_ALTAR = 11,
            SLG_MAP_OBJ_WONDER = 12,
            SLG_MAP_OBJ_DISCOVERY = 13
        }

        /** SlgMarchType enum. */
        enum SlgMarchType {
            SLG_MARCH_UNKNOWN = 0,
            SLG_MARCH_MOVE_AND_CAMP = 1,
            SLG_MARCH_ATTACK_MONSTER = 2,
            SLG_MARCH_ATTACK_TROOP = 3,
            SLG_MARCH_GATHER_RESOURCE = 4,
            SLG_MARCH_ATTACK_CITY = 5,
            SLG_MARCH_SCOUT = 6,
            SLG_MARCH_RALLY_START = 7,
            SLG_MARCH_RALLY_JOIN = 8,
            SLG_MARCH_RALLY_INTERCEPT = 9,
            SLG_MARCH_ATTACK_BUILDING = 10,
            SLG_MARCH_REINFORCE_GARRISON = 11,
            SLG_MARCH_BUILD_TERRITORY = 12,
            SLG_MARCH_ALLIANCE_TRADE = 13,
            SLG_MARCH_EXPLORE_DISCOVERY = 14,
            SLG_MARCH_MONSTER_SIEGE = 15
        }

        /** SlgTroopState enum. */
        enum SlgTroopState {
            SLG_TROOP_IDLE = 0,
            SLG_TROOP_MARCHING = 1,
            SLG_TROOP_CAMPING = 2,
            SLG_TROOP_GATHERING = 3,
            SLG_TROOP_FIGHTING = 4,
            SLG_TROOP_GARRISONED = 5,
            SLG_TROOP_RETURNING = 6
        }

        /** Properties of a SlgMapObjBrief. */
        interface ISlgMapObjBrief {

            /** SlgMapObjBrief obj_id */
            obj_id?: (number|Long|null);

            /** SlgMapObjBrief obj_type */
            obj_type?: (simplegoactor.client.SlgMapObjType|null);

            /** SlgMapObjBrief config_id */
            config_id?: (number|null);

            /** SlgMapObjBrief x */
            x?: (number|null);

            /** SlgMapObjBrief y */
            y?: (number|null);

            /** SlgMapObjBrief footprint */
            footprint?: (number|null);

            /** SlgMapObjBrief level */
            level?: (number|null);

            /** SlgMapObjBrief name */
            name?: (string|null);

            /** SlgMapObjBrief owner_player_id */
            owner_player_id?: (number|Long|null);

            /** SlgMapObjBrief owner_name */
            owner_name?: (string|null);

            /** SlgMapObjBrief alliance_id */
            alliance_id?: (number|Long|null);

            /** SlgMapObjBrief alliance_tag */
            alliance_tag?: (string|null);

            /** SlgMapObjBrief home_sector_id */
            home_sector_id?: (number|null);

            /** SlgMapObjBrief shield_end_ms */
            shield_end_ms?: (number|Long|null);

            /** SlgMapObjBrief burning */
            burning?: (boolean|null);

            /** SlgMapObjBrief cross_shadow */
            cross_shadow?: (boolean|null);

            /** SlgMapObjBrief hp_ratio_permille */
            hp_ratio_permille?: (number|null);

            /** SlgMapObjBrief battle_id */
            battle_id?: (number|Long|null);
        }

        /** Represents a SlgMapObjBrief. */
        class SlgMapObjBrief implements ISlgMapObjBrief {

            /**
             * Constructs a new SlgMapObjBrief.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgMapObjBrief);

            /** SlgMapObjBrief obj_id. */
            public obj_id: (number|Long);

            /** SlgMapObjBrief obj_type. */
            public obj_type: simplegoactor.client.SlgMapObjType;

            /** SlgMapObjBrief config_id. */
            public config_id: number;

            /** SlgMapObjBrief x. */
            public x: number;

            /** SlgMapObjBrief y. */
            public y: number;

            /** SlgMapObjBrief footprint. */
            public footprint: number;

            /** SlgMapObjBrief level. */
            public level: number;

            /** SlgMapObjBrief name. */
            public name: string;

            /** SlgMapObjBrief owner_player_id. */
            public owner_player_id: (number|Long);

            /** SlgMapObjBrief owner_name. */
            public owner_name: string;

            /** SlgMapObjBrief alliance_id. */
            public alliance_id: (number|Long);

            /** SlgMapObjBrief alliance_tag. */
            public alliance_tag: string;

            /** SlgMapObjBrief home_sector_id. */
            public home_sector_id: number;

            /** SlgMapObjBrief shield_end_ms. */
            public shield_end_ms: (number|Long);

            /** SlgMapObjBrief burning. */
            public burning: boolean;

            /** SlgMapObjBrief cross_shadow. */
            public cross_shadow: boolean;

            /** SlgMapObjBrief hp_ratio_permille. */
            public hp_ratio_permille: number;

            /** SlgMapObjBrief battle_id. */
            public battle_id: (number|Long);

            /**
             * Creates a new SlgMapObjBrief instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgMapObjBrief instance
             */
            public static create(properties?: simplegoactor.client.ISlgMapObjBrief): simplegoactor.client.SlgMapObjBrief;

            /**
             * Encodes the specified SlgMapObjBrief message. Does not implicitly {@link simplegoactor.client.SlgMapObjBrief.verify|verify} messages.
             * @param message SlgMapObjBrief message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgMapObjBrief, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgMapObjBrief message, length delimited. Does not implicitly {@link simplegoactor.client.SlgMapObjBrief.verify|verify} messages.
             * @param message SlgMapObjBrief message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgMapObjBrief, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgMapObjBrief message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgMapObjBrief
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgMapObjBrief;

            /**
             * Decodes a SlgMapObjBrief message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgMapObjBrief
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgMapObjBrief;

            /**
             * Verifies a SlgMapObjBrief message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgMapObjBrief message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgMapObjBrief
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgMapObjBrief;

            /**
             * Creates a plain object from a SlgMapObjBrief message. Also converts values to other types if specified.
             * @param message SlgMapObjBrief
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgMapObjBrief, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgMapObjBrief to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgMapObjBrief
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgMapObjDetail. */
        interface ISlgMapObjDetail {

            /** SlgMapObjDetail brief */
            brief?: (simplegoactor.client.ISlgMapObjBrief|null);

            /** SlgMapObjDetail remain_resource */
            remain_resource?: (number|Long|null);

            /** SlgMapObjDetail total_resource */
            total_resource?: (number|Long|null);

            /** SlgMapObjDetail garrison_troop_count */
            garrison_troop_count?: (number|null);

            /** SlgMapObjDetail build_progress_permille */
            build_progress_permille?: (number|null);

            /** SlgMapObjDetail occupy_alliance_name */
            occupy_alliance_name?: (string|null);

            /** SlgMapObjDetail power */
            power?: (number|Long|null);

            /** SlgMapObjDetail resource_item_id */
            resource_item_id?: (number|null);

            /** SlgMapObjDetail base_gather_rate_pm */
            base_gather_rate_pm?: (number|null);

            /** SlgMapObjDetail gathering_troop_id */
            gathering_troop_id?: (number|Long|null);

            /** SlgMapObjDetail gathering_player_id */
            gathering_player_id?: (number|Long|null);

            /** SlgMapObjDetail gathering_player_name */
            gathering_player_name?: (string|null);

            /** SlgMapObjDetail gathering_troop_count */
            gathering_troop_count?: (number|null);

            /** SlgMapObjDetail gathered_amount */
            gathered_amount?: (number|Long|null);

            /** SlgMapObjDetail gather_load_cap */
            gather_load_cap?: (number|Long|null);

            /** SlgMapObjDetail gather_speed_pm */
            gather_speed_pm?: (number|null);

            /** SlgMapObjDetail gather_remain_sec */
            gather_remain_sec?: (number|null);

            /** SlgMapObjDetail wall_hp */
            wall_hp?: (number|null);

            /** SlgMapObjDetail max_wall_hp */
            max_wall_hp?: (number|null);

            /** SlgMapObjDetail burn_end_ms */
            burn_end_ms?: (number|Long|null);
        }

        /** Represents a SlgMapObjDetail. */
        class SlgMapObjDetail implements ISlgMapObjDetail {

            /**
             * Constructs a new SlgMapObjDetail.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgMapObjDetail);

            /** SlgMapObjDetail brief. */
            public brief?: (simplegoactor.client.ISlgMapObjBrief|null);

            /** SlgMapObjDetail remain_resource. */
            public remain_resource: (number|Long);

            /** SlgMapObjDetail total_resource. */
            public total_resource: (number|Long);

            /** SlgMapObjDetail garrison_troop_count. */
            public garrison_troop_count: number;

            /** SlgMapObjDetail build_progress_permille. */
            public build_progress_permille: number;

            /** SlgMapObjDetail occupy_alliance_name. */
            public occupy_alliance_name: string;

            /** SlgMapObjDetail power. */
            public power: (number|Long);

            /** SlgMapObjDetail resource_item_id. */
            public resource_item_id: number;

            /** SlgMapObjDetail base_gather_rate_pm. */
            public base_gather_rate_pm: number;

            /** SlgMapObjDetail gathering_troop_id. */
            public gathering_troop_id: (number|Long);

            /** SlgMapObjDetail gathering_player_id. */
            public gathering_player_id: (number|Long);

            /** SlgMapObjDetail gathering_player_name. */
            public gathering_player_name: string;

            /** SlgMapObjDetail gathering_troop_count. */
            public gathering_troop_count: number;

            /** SlgMapObjDetail gathered_amount. */
            public gathered_amount: (number|Long);

            /** SlgMapObjDetail gather_load_cap. */
            public gather_load_cap: (number|Long);

            /** SlgMapObjDetail gather_speed_pm. */
            public gather_speed_pm: number;

            /** SlgMapObjDetail gather_remain_sec. */
            public gather_remain_sec: number;

            /** SlgMapObjDetail wall_hp. */
            public wall_hp: number;

            /** SlgMapObjDetail max_wall_hp. */
            public max_wall_hp: number;

            /** SlgMapObjDetail burn_end_ms. */
            public burn_end_ms: (number|Long);

            /**
             * Creates a new SlgMapObjDetail instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgMapObjDetail instance
             */
            public static create(properties?: simplegoactor.client.ISlgMapObjDetail): simplegoactor.client.SlgMapObjDetail;

            /**
             * Encodes the specified SlgMapObjDetail message. Does not implicitly {@link simplegoactor.client.SlgMapObjDetail.verify|verify} messages.
             * @param message SlgMapObjDetail message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgMapObjDetail, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgMapObjDetail message, length delimited. Does not implicitly {@link simplegoactor.client.SlgMapObjDetail.verify|verify} messages.
             * @param message SlgMapObjDetail message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgMapObjDetail, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgMapObjDetail message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgMapObjDetail
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgMapObjDetail;

            /**
             * Decodes a SlgMapObjDetail message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgMapObjDetail
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgMapObjDetail;

            /**
             * Verifies a SlgMapObjDetail message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgMapObjDetail message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgMapObjDetail
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgMapObjDetail;

            /**
             * Creates a plain object from a SlgMapObjDetail message. Also converts values to other types if specified.
             * @param message SlgMapObjDetail
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgMapObjDetail, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgMapObjDetail to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgMapObjDetail
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgTroopBrief. */
        interface ISlgTroopBrief {

            /** SlgTroopBrief troop_id */
            troop_id?: (number|Long|null);

            /** SlgTroopBrief owner_player_id */
            owner_player_id?: (number|Long|null);

            /** SlgTroopBrief owner_name */
            owner_name?: (string|null);

            /** SlgTroopBrief alliance_id */
            alliance_id?: (number|Long|null);

            /** SlgTroopBrief home_sector_id */
            home_sector_id?: (number|null);

            /** SlgTroopBrief march_type */
            march_type?: (simplegoactor.client.SlgMarchType|null);

            /** SlgTroopBrief state */
            state?: (simplegoactor.client.SlgTroopState|null);

            /** SlgTroopBrief primary_unit_class */
            primary_unit_class?: (number|null);

            /** SlgTroopBrief lead_hero_id */
            lead_hero_id?: (number|null);

            /** SlgTroopBrief hero_ids */
            hero_ids?: (number[]|null);

            /** SlgTroopBrief cur_x */
            cur_x?: (number|null);

            /** SlgTroopBrief cur_y */
            cur_y?: (number|null);

            /** SlgTroopBrief target_x */
            target_x?: (number|null);

            /** SlgTroopBrief target_y */
            target_y?: (number|null);

            /** SlgTroopBrief current_troops */
            current_troops?: (number|null);

            /** SlgTroopBrief max_troops */
            max_troops?: (number|null);

            /** SlgTroopBrief attack_range_x100 */
            attack_range_x100?: (number|null);

            /** SlgTroopBrief battle_id */
            battle_id?: (number|Long|null);

            /** SlgTroopBrief rally_id */
            rally_id?: (number|Long|null);

            /** SlgTroopBrief depart_time_ms */
            depart_time_ms?: (number|Long|null);

            /** SlgTroopBrief arrive_time_ms */
            arrive_time_ms?: (number|Long|null);

            /** SlgTroopBrief waypoints */
            waypoints?: (simplegoactor.client.ITilePos[]|null);

            /** SlgTroopBrief carried_resource_item_id */
            carried_resource_item_id?: (number|null);

            /** SlgTroopBrief carried_amount */
            carried_amount?: (number|Long|null);

            /** SlgTroopBrief load_cap */
            load_cap?: (number|Long|null);

            /** SlgTroopBrief gather_rate_pm */
            gather_rate_pm?: (number|null);

            /** SlgTroopBrief target_obj_id */
            target_obj_id?: (number|Long|null);
        }

        /** Represents a SlgTroopBrief. */
        class SlgTroopBrief implements ISlgTroopBrief {

            /**
             * Constructs a new SlgTroopBrief.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgTroopBrief);

            /** SlgTroopBrief troop_id. */
            public troop_id: (number|Long);

            /** SlgTroopBrief owner_player_id. */
            public owner_player_id: (number|Long);

            /** SlgTroopBrief owner_name. */
            public owner_name: string;

            /** SlgTroopBrief alliance_id. */
            public alliance_id: (number|Long);

            /** SlgTroopBrief home_sector_id. */
            public home_sector_id: number;

            /** SlgTroopBrief march_type. */
            public march_type: simplegoactor.client.SlgMarchType;

            /** SlgTroopBrief state. */
            public state: simplegoactor.client.SlgTroopState;

            /** SlgTroopBrief primary_unit_class. */
            public primary_unit_class: number;

            /** SlgTroopBrief lead_hero_id. */
            public lead_hero_id: number;

            /** SlgTroopBrief hero_ids. */
            public hero_ids: number[];

            /** SlgTroopBrief cur_x. */
            public cur_x: number;

            /** SlgTroopBrief cur_y. */
            public cur_y: number;

            /** SlgTroopBrief target_x. */
            public target_x: number;

            /** SlgTroopBrief target_y. */
            public target_y: number;

            /** SlgTroopBrief current_troops. */
            public current_troops: number;

            /** SlgTroopBrief max_troops. */
            public max_troops: number;

            /** SlgTroopBrief attack_range_x100. */
            public attack_range_x100: number;

            /** SlgTroopBrief battle_id. */
            public battle_id: (number|Long);

            /** SlgTroopBrief rally_id. */
            public rally_id: (number|Long);

            /** SlgTroopBrief depart_time_ms. */
            public depart_time_ms: (number|Long);

            /** SlgTroopBrief arrive_time_ms. */
            public arrive_time_ms: (number|Long);

            /** SlgTroopBrief waypoints. */
            public waypoints: simplegoactor.client.ITilePos[];

            /** SlgTroopBrief carried_resource_item_id. */
            public carried_resource_item_id: number;

            /** SlgTroopBrief carried_amount. */
            public carried_amount: (number|Long);

            /** SlgTroopBrief load_cap. */
            public load_cap: (number|Long);

            /** SlgTroopBrief gather_rate_pm. */
            public gather_rate_pm: number;

            /** SlgTroopBrief target_obj_id. */
            public target_obj_id: (number|Long);

            /**
             * Creates a new SlgTroopBrief instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgTroopBrief instance
             */
            public static create(properties?: simplegoactor.client.ISlgTroopBrief): simplegoactor.client.SlgTroopBrief;

            /**
             * Encodes the specified SlgTroopBrief message. Does not implicitly {@link simplegoactor.client.SlgTroopBrief.verify|verify} messages.
             * @param message SlgTroopBrief message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgTroopBrief, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgTroopBrief message, length delimited. Does not implicitly {@link simplegoactor.client.SlgTroopBrief.verify|verify} messages.
             * @param message SlgTroopBrief message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgTroopBrief, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgTroopBrief message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgTroopBrief
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgTroopBrief;

            /**
             * Decodes a SlgTroopBrief message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgTroopBrief
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgTroopBrief;

            /**
             * Verifies a SlgTroopBrief message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgTroopBrief message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgTroopBrief
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgTroopBrief;

            /**
             * Creates a plain object from a SlgTroopBrief message. Also converts values to other types if specified.
             * @param message SlgTroopBrief
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgTroopBrief, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgTroopBrief to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgTroopBrief
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgMarchLine. */
        interface ISlgMarchLine {

            /** SlgMarchLine troop_id */
            troop_id?: (number|Long|null);

            /** SlgMarchLine owner_player_id */
            owner_player_id?: (number|Long|null);

            /** SlgMarchLine alliance_id */
            alliance_id?: (number|Long|null);

            /** SlgMarchLine march_type */
            march_type?: (simplegoactor.client.SlgMarchType|null);

            /** SlgMarchLine line_style */
            line_style?: (number|null);

            /** SlgMarchLine depart_time_ms */
            depart_time_ms?: (number|Long|null);

            /** SlgMarchLine arrive_time_ms */
            arrive_time_ms?: (number|Long|null);

            /** SlgMarchLine waypoints */
            waypoints?: (simplegoactor.client.ITilePos[]|null);
        }

        /** Represents a SlgMarchLine. */
        class SlgMarchLine implements ISlgMarchLine {

            /**
             * Constructs a new SlgMarchLine.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgMarchLine);

            /** SlgMarchLine troop_id. */
            public troop_id: (number|Long);

            /** SlgMarchLine owner_player_id. */
            public owner_player_id: (number|Long);

            /** SlgMarchLine alliance_id. */
            public alliance_id: (number|Long);

            /** SlgMarchLine march_type. */
            public march_type: simplegoactor.client.SlgMarchType;

            /** SlgMarchLine line_style. */
            public line_style: number;

            /** SlgMarchLine depart_time_ms. */
            public depart_time_ms: (number|Long);

            /** SlgMarchLine arrive_time_ms. */
            public arrive_time_ms: (number|Long);

            /** SlgMarchLine waypoints. */
            public waypoints: simplegoactor.client.ITilePos[];

            /**
             * Creates a new SlgMarchLine instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgMarchLine instance
             */
            public static create(properties?: simplegoactor.client.ISlgMarchLine): simplegoactor.client.SlgMarchLine;

            /**
             * Encodes the specified SlgMarchLine message. Does not implicitly {@link simplegoactor.client.SlgMarchLine.verify|verify} messages.
             * @param message SlgMarchLine message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgMarchLine, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgMarchLine message, length delimited. Does not implicitly {@link simplegoactor.client.SlgMarchLine.verify|verify} messages.
             * @param message SlgMarchLine message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgMarchLine, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgMarchLine message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgMarchLine
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgMarchLine;

            /**
             * Decodes a SlgMarchLine message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgMarchLine
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgMarchLine;

            /**
             * Verifies a SlgMarchLine message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgMarchLine message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgMarchLine
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgMarchLine;

            /**
             * Creates a plain object from a SlgMarchLine message. Also converts values to other types if specified.
             * @param message SlgMarchLine
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgMarchLine, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgMarchLine to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgMarchLine
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgBattleUnitFrame. */
        interface ISlgBattleUnitFrame {

            /** SlgBattleUnitFrame unit_entity_id */
            unit_entity_id?: (number|Long|null);

            /** SlgBattleUnitFrame side */
            side?: (number|null);

            /** SlgBattleUnitFrame owner_player_id */
            owner_player_id?: (number|Long|null);

            /** SlgBattleUnitFrame name */
            name?: (string|null);

            /** SlgBattleUnitFrame lead_hero_id */
            lead_hero_id?: (number|null);

            /** SlgBattleUnitFrame unit_class */
            unit_class?: (number|null);

            /** SlgBattleUnitFrame x100 */
            x100?: (number|null);

            /** SlgBattleUnitFrame y100 */
            y100?: (number|null);

            /** SlgBattleUnitFrame current_troops */
            current_troops?: (number|null);

            /** SlgBattleUnitFrame max_troops */
            max_troops?: (number|null);

            /** SlgBattleUnitFrame shield_pool */
            shield_pool?: (number|null);

            /** SlgBattleUnitFrame rage */
            rage?: (number|null);

            /** SlgBattleUnitFrame lock_target_id */
            lock_target_id?: (number|Long|null);

            /** SlgBattleUnitFrame buffs */
            buffs?: (simplegoactor.client.ISlgActiveBuffView[]|null);
        }

        /** Represents a SlgBattleUnitFrame. */
        class SlgBattleUnitFrame implements ISlgBattleUnitFrame {

            /**
             * Constructs a new SlgBattleUnitFrame.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgBattleUnitFrame);

            /** SlgBattleUnitFrame unit_entity_id. */
            public unit_entity_id: (number|Long);

            /** SlgBattleUnitFrame side. */
            public side: number;

            /** SlgBattleUnitFrame owner_player_id. */
            public owner_player_id: (number|Long);

            /** SlgBattleUnitFrame name. */
            public name: string;

            /** SlgBattleUnitFrame lead_hero_id. */
            public lead_hero_id: number;

            /** SlgBattleUnitFrame unit_class. */
            public unit_class: number;

            /** SlgBattleUnitFrame x100. */
            public x100: number;

            /** SlgBattleUnitFrame y100. */
            public y100: number;

            /** SlgBattleUnitFrame current_troops. */
            public current_troops: number;

            /** SlgBattleUnitFrame max_troops. */
            public max_troops: number;

            /** SlgBattleUnitFrame shield_pool. */
            public shield_pool: number;

            /** SlgBattleUnitFrame rage. */
            public rage: number;

            /** SlgBattleUnitFrame lock_target_id. */
            public lock_target_id: (number|Long);

            /** SlgBattleUnitFrame buffs. */
            public buffs: simplegoactor.client.ISlgActiveBuffView[];

            /**
             * Creates a new SlgBattleUnitFrame instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgBattleUnitFrame instance
             */
            public static create(properties?: simplegoactor.client.ISlgBattleUnitFrame): simplegoactor.client.SlgBattleUnitFrame;

            /**
             * Encodes the specified SlgBattleUnitFrame message. Does not implicitly {@link simplegoactor.client.SlgBattleUnitFrame.verify|verify} messages.
             * @param message SlgBattleUnitFrame message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgBattleUnitFrame, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgBattleUnitFrame message, length delimited. Does not implicitly {@link simplegoactor.client.SlgBattleUnitFrame.verify|verify} messages.
             * @param message SlgBattleUnitFrame message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgBattleUnitFrame, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgBattleUnitFrame message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgBattleUnitFrame
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgBattleUnitFrame;

            /**
             * Decodes a SlgBattleUnitFrame message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgBattleUnitFrame
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgBattleUnitFrame;

            /**
             * Verifies a SlgBattleUnitFrame message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgBattleUnitFrame message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgBattleUnitFrame
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgBattleUnitFrame;

            /**
             * Creates a plain object from a SlgBattleUnitFrame message. Also converts values to other types if specified.
             * @param message SlgBattleUnitFrame
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgBattleUnitFrame, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgBattleUnitFrame to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgBattleUnitFrame
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgActiveBuffView. */
        interface ISlgActiveBuffView {

            /** SlgActiveBuffView buff_id */
            buff_id?: (number|null);

            /** SlgActiveBuffView stacks */
            stacks?: (number|null);

            /** SlgActiveBuffView remain_rounds */
            remain_rounds?: (number|null);

            /** SlgActiveBuffView is_debuff */
            is_debuff?: (boolean|null);
        }

        /** Represents a SlgActiveBuffView. */
        class SlgActiveBuffView implements ISlgActiveBuffView {

            /**
             * Constructs a new SlgActiveBuffView.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgActiveBuffView);

            /** SlgActiveBuffView buff_id. */
            public buff_id: number;

            /** SlgActiveBuffView stacks. */
            public stacks: number;

            /** SlgActiveBuffView remain_rounds. */
            public remain_rounds: number;

            /** SlgActiveBuffView is_debuff. */
            public is_debuff: boolean;

            /**
             * Creates a new SlgActiveBuffView instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgActiveBuffView instance
             */
            public static create(properties?: simplegoactor.client.ISlgActiveBuffView): simplegoactor.client.SlgActiveBuffView;

            /**
             * Encodes the specified SlgActiveBuffView message. Does not implicitly {@link simplegoactor.client.SlgActiveBuffView.verify|verify} messages.
             * @param message SlgActiveBuffView message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgActiveBuffView, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgActiveBuffView message, length delimited. Does not implicitly {@link simplegoactor.client.SlgActiveBuffView.verify|verify} messages.
             * @param message SlgActiveBuffView message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgActiveBuffView, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgActiveBuffView message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgActiveBuffView
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgActiveBuffView;

            /**
             * Decodes a SlgActiveBuffView message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgActiveBuffView
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgActiveBuffView;

            /**
             * Verifies a SlgActiveBuffView message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgActiveBuffView message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgActiveBuffView
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgActiveBuffView;

            /**
             * Creates a plain object from a SlgActiveBuffView message. Also converts values to other types if specified.
             * @param message SlgActiveBuffView
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgActiveBuffView, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgActiveBuffView to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgActiveBuffView
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgBattleEventFrame. */
        interface ISlgBattleEventFrame {

            /** SlgBattleEventFrame event_type */
            event_type?: (number|null);

            /** SlgBattleEventFrame source_id */
            source_id?: (number|Long|null);

            /** SlgBattleEventFrame target_id */
            target_id?: (number|Long|null);

            /** SlgBattleEventFrame skill_id */
            skill_id?: (number|null);

            /** SlgBattleEventFrame value */
            value?: (number|null);

            /** SlgBattleEventFrame crit */
            crit?: (boolean|null);

            /** SlgBattleEventFrame aoe_radius_x100 */
            aoe_radius_x100?: (number|null);

            /** SlgBattleEventFrame label */
            label?: (string|null);
        }

        /** Represents a SlgBattleEventFrame. */
        class SlgBattleEventFrame implements ISlgBattleEventFrame {

            /**
             * Constructs a new SlgBattleEventFrame.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgBattleEventFrame);

            /** SlgBattleEventFrame event_type. */
            public event_type: number;

            /** SlgBattleEventFrame source_id. */
            public source_id: (number|Long);

            /** SlgBattleEventFrame target_id. */
            public target_id: (number|Long);

            /** SlgBattleEventFrame skill_id. */
            public skill_id: number;

            /** SlgBattleEventFrame value. */
            public value: number;

            /** SlgBattleEventFrame crit. */
            public crit: boolean;

            /** SlgBattleEventFrame aoe_radius_x100. */
            public aoe_radius_x100: number;

            /** SlgBattleEventFrame label. */
            public label: string;

            /**
             * Creates a new SlgBattleEventFrame instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgBattleEventFrame instance
             */
            public static create(properties?: simplegoactor.client.ISlgBattleEventFrame): simplegoactor.client.SlgBattleEventFrame;

            /**
             * Encodes the specified SlgBattleEventFrame message. Does not implicitly {@link simplegoactor.client.SlgBattleEventFrame.verify|verify} messages.
             * @param message SlgBattleEventFrame message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgBattleEventFrame, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgBattleEventFrame message, length delimited. Does not implicitly {@link simplegoactor.client.SlgBattleEventFrame.verify|verify} messages.
             * @param message SlgBattleEventFrame message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgBattleEventFrame, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgBattleEventFrame message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgBattleEventFrame
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgBattleEventFrame;

            /**
             * Decodes a SlgBattleEventFrame message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgBattleEventFrame
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgBattleEventFrame;

            /**
             * Verifies a SlgBattleEventFrame message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgBattleEventFrame message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgBattleEventFrame
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgBattleEventFrame;

            /**
             * Creates a plain object from a SlgBattleEventFrame message. Also converts values to other types if specified.
             * @param message SlgBattleEventFrame
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgBattleEventFrame, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgBattleEventFrame to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgBattleEventFrame
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgBookmark. */
        interface ISlgBookmark {

            /** SlgBookmark id */
            id?: (string|null);

            /** SlgBookmark label */
            label?: (string|null);

            /** SlgBookmark server_id */
            server_id?: (number|null);

            /** SlgBookmark x */
            x?: (number|null);

            /** SlgBookmark y */
            y?: (number|null);

            /** SlgBookmark tag */
            tag?: (number|null);
        }

        /** Represents a SlgBookmark. */
        class SlgBookmark implements ISlgBookmark {

            /**
             * Constructs a new SlgBookmark.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgBookmark);

            /** SlgBookmark id. */
            public id: string;

            /** SlgBookmark label. */
            public label: string;

            /** SlgBookmark server_id. */
            public server_id: number;

            /** SlgBookmark x. */
            public x: number;

            /** SlgBookmark y. */
            public y: number;

            /** SlgBookmark tag. */
            public tag: number;

            /**
             * Creates a new SlgBookmark instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgBookmark instance
             */
            public static create(properties?: simplegoactor.client.ISlgBookmark): simplegoactor.client.SlgBookmark;

            /**
             * Encodes the specified SlgBookmark message. Does not implicitly {@link simplegoactor.client.SlgBookmark.verify|verify} messages.
             * @param message SlgBookmark message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgBookmark, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgBookmark message, length delimited. Does not implicitly {@link simplegoactor.client.SlgBookmark.verify|verify} messages.
             * @param message SlgBookmark message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgBookmark, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgBookmark message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgBookmark
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgBookmark;

            /**
             * Decodes a SlgBookmark message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgBookmark
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgBookmark;

            /**
             * Verifies a SlgBookmark message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgBookmark message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgBookmark
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgBookmark;

            /**
             * Creates a plain object from a SlgBookmark message. Also converts values to other types if specified.
             * @param message SlgBookmark
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgBookmark, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgBookmark to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgBookmark
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgRallyMemberInfo. */
        interface ISlgRallyMemberInfo {

            /** SlgRallyMemberInfo player_id */
            player_id?: (number|Long|null);

            /** SlgRallyMemberInfo nickname */
            nickname?: (string|null);

            /** SlgRallyMemberInfo lead_hero_id */
            lead_hero_id?: (number|null);

            /** SlgRallyMemberInfo troops */
            troops?: (number|null);

            /** SlgRallyMemberInfo arrived */
            arrived?: (boolean|null);

            /** SlgRallyMemberInfo arrive_time_ms */
            arrive_time_ms?: (number|Long|null);
        }

        /** Represents a SlgRallyMemberInfo. */
        class SlgRallyMemberInfo implements ISlgRallyMemberInfo {

            /**
             * Constructs a new SlgRallyMemberInfo.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgRallyMemberInfo);

            /** SlgRallyMemberInfo player_id. */
            public player_id: (number|Long);

            /** SlgRallyMemberInfo nickname. */
            public nickname: string;

            /** SlgRallyMemberInfo lead_hero_id. */
            public lead_hero_id: number;

            /** SlgRallyMemberInfo troops. */
            public troops: number;

            /** SlgRallyMemberInfo arrived. */
            public arrived: boolean;

            /** SlgRallyMemberInfo arrive_time_ms. */
            public arrive_time_ms: (number|Long);

            /**
             * Creates a new SlgRallyMemberInfo instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgRallyMemberInfo instance
             */
            public static create(properties?: simplegoactor.client.ISlgRallyMemberInfo): simplegoactor.client.SlgRallyMemberInfo;

            /**
             * Encodes the specified SlgRallyMemberInfo message. Does not implicitly {@link simplegoactor.client.SlgRallyMemberInfo.verify|verify} messages.
             * @param message SlgRallyMemberInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgRallyMemberInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgRallyMemberInfo message, length delimited. Does not implicitly {@link simplegoactor.client.SlgRallyMemberInfo.verify|verify} messages.
             * @param message SlgRallyMemberInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgRallyMemberInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgRallyMemberInfo message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgRallyMemberInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgRallyMemberInfo;

            /**
             * Decodes a SlgRallyMemberInfo message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgRallyMemberInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgRallyMemberInfo;

            /**
             * Verifies a SlgRallyMemberInfo message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgRallyMemberInfo message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgRallyMemberInfo
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgRallyMemberInfo;

            /**
             * Creates a plain object from a SlgRallyMemberInfo message. Also converts values to other types if specified.
             * @param message SlgRallyMemberInfo
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgRallyMemberInfo, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgRallyMemberInfo to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgRallyMemberInfo
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgRallyInfo. */
        interface ISlgRallyInfo {

            /** SlgRallyInfo rally_id */
            rally_id?: (number|Long|null);

            /** SlgRallyInfo server_id */
            server_id?: (number|null);

            /** SlgRallyInfo alliance_id */
            alliance_id?: (number|Long|null);

            /** SlgRallyInfo leader_player_id */
            leader_player_id?: (number|Long|null);

            /** SlgRallyInfo leader_name */
            leader_name?: (string|null);

            /** SlgRallyInfo target_obj_id */
            target_obj_id?: (number|Long|null);

            /** SlgRallyInfo target_name */
            target_name?: (string|null);

            /** SlgRallyInfo target_x */
            target_x?: (number|null);

            /** SlgRallyInfo target_y */
            target_y?: (number|null);

            /** SlgRallyInfo state */
            state?: (number|null);

            /** SlgRallyInfo launch_time_ms */
            launch_time_ms?: (number|Long|null);

            /** SlgRallyInfo total_troops */
            total_troops?: (number|null);

            /** SlgRallyInfo max_troops */
            max_troops?: (number|null);

            /** SlgRallyInfo members */
            members?: (simplegoactor.client.ISlgRallyMemberInfo[]|null);

            /** SlgRallyInfo leader_city_x */
            leader_city_x?: (number|null);

            /** SlgRallyInfo leader_city_y */
            leader_city_y?: (number|null);
        }

        /** Represents a SlgRallyInfo. */
        class SlgRallyInfo implements ISlgRallyInfo {

            /**
             * Constructs a new SlgRallyInfo.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgRallyInfo);

            /** SlgRallyInfo rally_id. */
            public rally_id: (number|Long);

            /** SlgRallyInfo server_id. */
            public server_id: number;

            /** SlgRallyInfo alliance_id. */
            public alliance_id: (number|Long);

            /** SlgRallyInfo leader_player_id. */
            public leader_player_id: (number|Long);

            /** SlgRallyInfo leader_name. */
            public leader_name: string;

            /** SlgRallyInfo target_obj_id. */
            public target_obj_id: (number|Long);

            /** SlgRallyInfo target_name. */
            public target_name: string;

            /** SlgRallyInfo target_x. */
            public target_x: number;

            /** SlgRallyInfo target_y. */
            public target_y: number;

            /** SlgRallyInfo state. */
            public state: number;

            /** SlgRallyInfo launch_time_ms. */
            public launch_time_ms: (number|Long);

            /** SlgRallyInfo total_troops. */
            public total_troops: number;

            /** SlgRallyInfo max_troops. */
            public max_troops: number;

            /** SlgRallyInfo members. */
            public members: simplegoactor.client.ISlgRallyMemberInfo[];

            /** SlgRallyInfo leader_city_x. */
            public leader_city_x: number;

            /** SlgRallyInfo leader_city_y. */
            public leader_city_y: number;

            /**
             * Creates a new SlgRallyInfo instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgRallyInfo instance
             */
            public static create(properties?: simplegoactor.client.ISlgRallyInfo): simplegoactor.client.SlgRallyInfo;

            /**
             * Encodes the specified SlgRallyInfo message. Does not implicitly {@link simplegoactor.client.SlgRallyInfo.verify|verify} messages.
             * @param message SlgRallyInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgRallyInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgRallyInfo message, length delimited. Does not implicitly {@link simplegoactor.client.SlgRallyInfo.verify|verify} messages.
             * @param message SlgRallyInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgRallyInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgRallyInfo message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgRallyInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgRallyInfo;

            /**
             * Decodes a SlgRallyInfo message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgRallyInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgRallyInfo;

            /**
             * Verifies a SlgRallyInfo message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgRallyInfo message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgRallyInfo
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgRallyInfo;

            /**
             * Creates a plain object from a SlgRallyInfo message. Also converts values to other types if specified.
             * @param message SlgRallyInfo
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgRallyInfo, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgRallyInfo to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgRallyInfo
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgStrategicNode. */
        interface ISlgStrategicNode {

            /** SlgStrategicNode obj_id */
            obj_id?: (number|Long|null);

            /** SlgStrategicNode obj_type */
            obj_type?: (simplegoactor.client.SlgMapObjType|null);

            /** SlgStrategicNode name */
            name?: (string|null);

            /** SlgStrategicNode x */
            x?: (number|null);

            /** SlgStrategicNode y */
            y?: (number|null);

            /** SlgStrategicNode owner_alliance_id */
            owner_alliance_id?: (number|Long|null);

            /** SlgStrategicNode owner_alliance_name */
            owner_alliance_name?: (string|null);
        }

        /** Represents a SlgStrategicNode. */
        class SlgStrategicNode implements ISlgStrategicNode {

            /**
             * Constructs a new SlgStrategicNode.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgStrategicNode);

            /** SlgStrategicNode obj_id. */
            public obj_id: (number|Long);

            /** SlgStrategicNode obj_type. */
            public obj_type: simplegoactor.client.SlgMapObjType;

            /** SlgStrategicNode name. */
            public name: string;

            /** SlgStrategicNode x. */
            public x: number;

            /** SlgStrategicNode y. */
            public y: number;

            /** SlgStrategicNode owner_alliance_id. */
            public owner_alliance_id: (number|Long);

            /** SlgStrategicNode owner_alliance_name. */
            public owner_alliance_name: string;

            /**
             * Creates a new SlgStrategicNode instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgStrategicNode instance
             */
            public static create(properties?: simplegoactor.client.ISlgStrategicNode): simplegoactor.client.SlgStrategicNode;

            /**
             * Encodes the specified SlgStrategicNode message. Does not implicitly {@link simplegoactor.client.SlgStrategicNode.verify|verify} messages.
             * @param message SlgStrategicNode message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgStrategicNode, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgStrategicNode message, length delimited. Does not implicitly {@link simplegoactor.client.SlgStrategicNode.verify|verify} messages.
             * @param message SlgStrategicNode message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgStrategicNode, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgStrategicNode message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgStrategicNode
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgStrategicNode;

            /**
             * Decodes a SlgStrategicNode message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgStrategicNode
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgStrategicNode;

            /**
             * Verifies a SlgStrategicNode message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgStrategicNode message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgStrategicNode
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgStrategicNode;

            /**
             * Creates a plain object from a SlgStrategicNode message. Also converts values to other types if specified.
             * @param message SlgStrategicNode
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgStrategicNode, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgStrategicNode to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgStrategicNode
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgMacroTerritory. */
        interface ISlgMacroTerritory {

            /** SlgMacroTerritory alliance_id */
            alliance_id?: (number|Long|null);

            /** SlgMacroTerritory alliance_name */
            alliance_name?: (string|null);

            /** SlgMacroTerritory center_x */
            center_x?: (number|null);

            /** SlgMacroTerritory center_y */
            center_y?: (number|null);

            /** SlgMacroTerritory radius */
            radius?: (number|null);

            /** SlgMacroTerritory home_sector_id */
            home_sector_id?: (number|null);
        }

        /** Represents a SlgMacroTerritory. */
        class SlgMacroTerritory implements ISlgMacroTerritory {

            /**
             * Constructs a new SlgMacroTerritory.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgMacroTerritory);

            /** SlgMacroTerritory alliance_id. */
            public alliance_id: (number|Long);

            /** SlgMacroTerritory alliance_name. */
            public alliance_name: string;

            /** SlgMacroTerritory center_x. */
            public center_x: number;

            /** SlgMacroTerritory center_y. */
            public center_y: number;

            /** SlgMacroTerritory radius. */
            public radius: number;

            /** SlgMacroTerritory home_sector_id. */
            public home_sector_id: number;

            /**
             * Creates a new SlgMacroTerritory instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgMacroTerritory instance
             */
            public static create(properties?: simplegoactor.client.ISlgMacroTerritory): simplegoactor.client.SlgMacroTerritory;

            /**
             * Encodes the specified SlgMacroTerritory message. Does not implicitly {@link simplegoactor.client.SlgMacroTerritory.verify|verify} messages.
             * @param message SlgMacroTerritory message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgMacroTerritory, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgMacroTerritory message, length delimited. Does not implicitly {@link simplegoactor.client.SlgMacroTerritory.verify|verify} messages.
             * @param message SlgMacroTerritory message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgMacroTerritory, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgMacroTerritory message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgMacroTerritory
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgMacroTerritory;

            /**
             * Decodes a SlgMacroTerritory message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgMacroTerritory
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgMacroTerritory;

            /**
             * Verifies a SlgMacroTerritory message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgMacroTerritory message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgMacroTerritory
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgMacroTerritory;

            /**
             * Creates a plain object from a SlgMacroTerritory message. Also converts values to other types if specified.
             * @param message SlgMacroTerritory
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgMacroTerritory, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgMacroTerritory to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgMacroTerritory
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgMacroHotspot. */
        interface ISlgMacroHotspot {

            /** SlgMacroHotspot hotspot_type */
            hotspot_type?: (number|null);

            /** SlgMacroHotspot x */
            x?: (number|null);

            /** SlgMacroHotspot y */
            y?: (number|null);

            /** SlgMacroHotspot label */
            label?: (string|null);

            /** SlgMacroHotspot owner_alliance_id */
            owner_alliance_id?: (number|Long|null);
        }

        /** Represents a SlgMacroHotspot. */
        class SlgMacroHotspot implements ISlgMacroHotspot {

            /**
             * Constructs a new SlgMacroHotspot.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgMacroHotspot);

            /** SlgMacroHotspot hotspot_type. */
            public hotspot_type: number;

            /** SlgMacroHotspot x. */
            public x: number;

            /** SlgMacroHotspot y. */
            public y: number;

            /** SlgMacroHotspot label. */
            public label: string;

            /** SlgMacroHotspot owner_alliance_id. */
            public owner_alliance_id: (number|Long);

            /**
             * Creates a new SlgMacroHotspot instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgMacroHotspot instance
             */
            public static create(properties?: simplegoactor.client.ISlgMacroHotspot): simplegoactor.client.SlgMacroHotspot;

            /**
             * Encodes the specified SlgMacroHotspot message. Does not implicitly {@link simplegoactor.client.SlgMacroHotspot.verify|verify} messages.
             * @param message SlgMacroHotspot message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgMacroHotspot, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgMacroHotspot message, length delimited. Does not implicitly {@link simplegoactor.client.SlgMacroHotspot.verify|verify} messages.
             * @param message SlgMacroHotspot message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgMacroHotspot, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgMacroHotspot message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgMacroHotspot
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgMacroHotspot;

            /**
             * Decodes a SlgMacroHotspot message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgMacroHotspot
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgMacroHotspot;

            /**
             * Verifies a SlgMacroHotspot message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgMacroHotspot message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgMacroHotspot
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgMacroHotspot;

            /**
             * Creates a plain object from a SlgMacroHotspot message. Also converts values to other types if specified.
             * @param message SlgMacroHotspot
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgMacroHotspot, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgMacroHotspot to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgMacroHotspot
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgMigratePreviewReq. */
        interface ISlgMigratePreviewReq {
        }

        /** Represents a SlgMigratePreviewReq. */
        class SlgMigratePreviewReq implements ISlgMigratePreviewReq {

            /**
             * Constructs a new SlgMigratePreviewReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgMigratePreviewReq);

            /**
             * Creates a new SlgMigratePreviewReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgMigratePreviewReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgMigratePreviewReq): simplegoactor.client.SlgMigratePreviewReq;

            /**
             * Encodes the specified SlgMigratePreviewReq message. Does not implicitly {@link simplegoactor.client.SlgMigratePreviewReq.verify|verify} messages.
             * @param message SlgMigratePreviewReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgMigratePreviewReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgMigratePreviewReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgMigratePreviewReq.verify|verify} messages.
             * @param message SlgMigratePreviewReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgMigratePreviewReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgMigratePreviewReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgMigratePreviewReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgMigratePreviewReq;

            /**
             * Decodes a SlgMigratePreviewReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgMigratePreviewReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgMigratePreviewReq;

            /**
             * Verifies a SlgMigratePreviewReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgMigratePreviewReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgMigratePreviewReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgMigratePreviewReq;

            /**
             * Creates a plain object from a SlgMigratePreviewReq message. Also converts values to other types if specified.
             * @param message SlgMigratePreviewReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgMigratePreviewReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgMigratePreviewReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgMigratePreviewReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgMigratePreviewResp. */
        interface ISlgMigratePreviewResp {

            /** SlgMigratePreviewResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgMigratePreviewResp current_sector_id */
            current_sector_id?: (number|null);

            /** SlgMigratePreviewResp migrate_item_count */
            migrate_item_count?: (number|Long|null);

            /** SlgMigratePreviewResp cooldown_remain_sec */
            cooldown_remain_sec?: (number|Long|null);

            /** SlgMigratePreviewResp no_alliance_ok */
            no_alliance_ok?: (boolean|null);

            /** SlgMigratePreviewResp no_march_ok */
            no_march_ok?: (boolean|null);

            /** SlgMigratePreviewResp not_in_kvk_ok */
            not_in_kvk_ok?: (boolean|null);

            /** SlgMigratePreviewResp item_enough_ok */
            item_enough_ok?: (boolean|null);

            /** SlgMigratePreviewResp targets */
            targets?: (simplegoactor.client.ISlgMigrateTargetSector[]|null);
        }

        /** Represents a SlgMigratePreviewResp. */
        class SlgMigratePreviewResp implements ISlgMigratePreviewResp {

            /**
             * Constructs a new SlgMigratePreviewResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgMigratePreviewResp);

            /** SlgMigratePreviewResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgMigratePreviewResp current_sector_id. */
            public current_sector_id: number;

            /** SlgMigratePreviewResp migrate_item_count. */
            public migrate_item_count: (number|Long);

            /** SlgMigratePreviewResp cooldown_remain_sec. */
            public cooldown_remain_sec: (number|Long);

            /** SlgMigratePreviewResp no_alliance_ok. */
            public no_alliance_ok: boolean;

            /** SlgMigratePreviewResp no_march_ok. */
            public no_march_ok: boolean;

            /** SlgMigratePreviewResp not_in_kvk_ok. */
            public not_in_kvk_ok: boolean;

            /** SlgMigratePreviewResp item_enough_ok. */
            public item_enough_ok: boolean;

            /** SlgMigratePreviewResp targets. */
            public targets: simplegoactor.client.ISlgMigrateTargetSector[];

            /**
             * Creates a new SlgMigratePreviewResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgMigratePreviewResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgMigratePreviewResp): simplegoactor.client.SlgMigratePreviewResp;

            /**
             * Encodes the specified SlgMigratePreviewResp message. Does not implicitly {@link simplegoactor.client.SlgMigratePreviewResp.verify|verify} messages.
             * @param message SlgMigratePreviewResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgMigratePreviewResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgMigratePreviewResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgMigratePreviewResp.verify|verify} messages.
             * @param message SlgMigratePreviewResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgMigratePreviewResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgMigratePreviewResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgMigratePreviewResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgMigratePreviewResp;

            /**
             * Decodes a SlgMigratePreviewResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgMigratePreviewResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgMigratePreviewResp;

            /**
             * Verifies a SlgMigratePreviewResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgMigratePreviewResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgMigratePreviewResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgMigratePreviewResp;

            /**
             * Creates a plain object from a SlgMigratePreviewResp message. Also converts values to other types if specified.
             * @param message SlgMigratePreviewResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgMigratePreviewResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgMigratePreviewResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgMigratePreviewResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgMigrateServerReq. */
        interface ISlgMigrateServerReq {

            /** SlgMigrateServerReq target_sector_id */
            target_sector_id?: (number|null);
        }

        /** Represents a SlgMigrateServerReq. */
        class SlgMigrateServerReq implements ISlgMigrateServerReq {

            /**
             * Constructs a new SlgMigrateServerReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgMigrateServerReq);

            /** SlgMigrateServerReq target_sector_id. */
            public target_sector_id: number;

            /**
             * Creates a new SlgMigrateServerReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgMigrateServerReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgMigrateServerReq): simplegoactor.client.SlgMigrateServerReq;

            /**
             * Encodes the specified SlgMigrateServerReq message. Does not implicitly {@link simplegoactor.client.SlgMigrateServerReq.verify|verify} messages.
             * @param message SlgMigrateServerReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgMigrateServerReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgMigrateServerReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgMigrateServerReq.verify|verify} messages.
             * @param message SlgMigrateServerReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgMigrateServerReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgMigrateServerReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgMigrateServerReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgMigrateServerReq;

            /**
             * Decodes a SlgMigrateServerReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgMigrateServerReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgMigrateServerReq;

            /**
             * Verifies a SlgMigrateServerReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgMigrateServerReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgMigrateServerReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgMigrateServerReq;

            /**
             * Creates a plain object from a SlgMigrateServerReq message. Also converts values to other types if specified.
             * @param message SlgMigrateServerReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgMigrateServerReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgMigrateServerReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgMigrateServerReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgMigrateServerResp. */
        interface ISlgMigrateServerResp {

            /** SlgMigrateServerResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgMigrateServerResp target_server_id */
            target_server_id?: (number|null);

            /** SlgMigrateServerResp target_ws_url */
            target_ws_url?: (string|null);

            /** SlgMigrateServerResp transfer_token */
            transfer_token?: (string|null);

            /** SlgMigrateServerResp new_x */
            new_x?: (number|null);

            /** SlgMigrateServerResp new_y */
            new_y?: (number|null);
        }

        /** Represents a SlgMigrateServerResp. */
        class SlgMigrateServerResp implements ISlgMigrateServerResp {

            /**
             * Constructs a new SlgMigrateServerResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgMigrateServerResp);

            /** SlgMigrateServerResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgMigrateServerResp target_server_id. */
            public target_server_id: number;

            /** SlgMigrateServerResp target_ws_url. */
            public target_ws_url: string;

            /** SlgMigrateServerResp transfer_token. */
            public transfer_token: string;

            /** SlgMigrateServerResp new_x. */
            public new_x: number;

            /** SlgMigrateServerResp new_y. */
            public new_y: number;

            /**
             * Creates a new SlgMigrateServerResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgMigrateServerResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgMigrateServerResp): simplegoactor.client.SlgMigrateServerResp;

            /**
             * Encodes the specified SlgMigrateServerResp message. Does not implicitly {@link simplegoactor.client.SlgMigrateServerResp.verify|verify} messages.
             * @param message SlgMigrateServerResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgMigrateServerResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgMigrateServerResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgMigrateServerResp.verify|verify} messages.
             * @param message SlgMigrateServerResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgMigrateServerResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgMigrateServerResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgMigrateServerResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgMigrateServerResp;

            /**
             * Decodes a SlgMigrateServerResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgMigrateServerResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgMigrateServerResp;

            /**
             * Verifies a SlgMigrateServerResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgMigrateServerResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgMigrateServerResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgMigrateServerResp;

            /**
             * Creates a plain object from a SlgMigrateServerResp message. Also converts values to other types if specified.
             * @param message SlgMigrateServerResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgMigrateServerResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgMigrateServerResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgMigrateServerResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgKvkInfoReq. */
        interface ISlgKvkInfoReq {
        }

        /** Represents a SlgKvkInfoReq. */
        class SlgKvkInfoReq implements ISlgKvkInfoReq {

            /**
             * Constructs a new SlgKvkInfoReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgKvkInfoReq);

            /**
             * Creates a new SlgKvkInfoReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgKvkInfoReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgKvkInfoReq): simplegoactor.client.SlgKvkInfoReq;

            /**
             * Encodes the specified SlgKvkInfoReq message. Does not implicitly {@link simplegoactor.client.SlgKvkInfoReq.verify|verify} messages.
             * @param message SlgKvkInfoReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgKvkInfoReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgKvkInfoReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgKvkInfoReq.verify|verify} messages.
             * @param message SlgKvkInfoReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgKvkInfoReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgKvkInfoReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgKvkInfoReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgKvkInfoReq;

            /**
             * Decodes a SlgKvkInfoReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgKvkInfoReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgKvkInfoReq;

            /**
             * Verifies a SlgKvkInfoReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgKvkInfoReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgKvkInfoReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgKvkInfoReq;

            /**
             * Creates a plain object from a SlgKvkInfoReq message. Also converts values to other types if specified.
             * @param message SlgKvkInfoReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgKvkInfoReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgKvkInfoReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgKvkInfoReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgKvkInfoResp. */
        interface ISlgKvkInfoResp {

            /** SlgKvkInfoResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgKvkInfoResp season_id */
            season_id?: (number|null);

            /** SlgKvkInfoResp season_name */
            season_name?: (string|null);

            /** SlgKvkInfoResp phase */
            phase?: (number|null);

            /** SlgKvkInfoResp phase_end_time_ms */
            phase_end_time_ms?: (number|Long|null);

            /** SlgKvkInfoResp kvk_server_id */
            kvk_server_id?: (number|null);

            /** SlgKvkInfoResp in_kvk_server */
            in_kvk_server?: (boolean|null);

            /** SlgKvkInfoResp teleport_item_count */
            teleport_item_count?: (number|Long|null);

            /** SlgKvkInfoResp my_kvk_score */
            my_kvk_score?: (number|Long|null);

            /** SlgKvkInfoResp sector_scores */
            sector_scores?: (simplegoactor.client.ISlgKvkSectorScore[]|null);
        }

        /** Represents a SlgKvkInfoResp. */
        class SlgKvkInfoResp implements ISlgKvkInfoResp {

            /**
             * Constructs a new SlgKvkInfoResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgKvkInfoResp);

            /** SlgKvkInfoResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgKvkInfoResp season_id. */
            public season_id: number;

            /** SlgKvkInfoResp season_name. */
            public season_name: string;

            /** SlgKvkInfoResp phase. */
            public phase: number;

            /** SlgKvkInfoResp phase_end_time_ms. */
            public phase_end_time_ms: (number|Long);

            /** SlgKvkInfoResp kvk_server_id. */
            public kvk_server_id: number;

            /** SlgKvkInfoResp in_kvk_server. */
            public in_kvk_server: boolean;

            /** SlgKvkInfoResp teleport_item_count. */
            public teleport_item_count: (number|Long);

            /** SlgKvkInfoResp my_kvk_score. */
            public my_kvk_score: (number|Long);

            /** SlgKvkInfoResp sector_scores. */
            public sector_scores: simplegoactor.client.ISlgKvkSectorScore[];

            /**
             * Creates a new SlgKvkInfoResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgKvkInfoResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgKvkInfoResp): simplegoactor.client.SlgKvkInfoResp;

            /**
             * Encodes the specified SlgKvkInfoResp message. Does not implicitly {@link simplegoactor.client.SlgKvkInfoResp.verify|verify} messages.
             * @param message SlgKvkInfoResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgKvkInfoResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgKvkInfoResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgKvkInfoResp.verify|verify} messages.
             * @param message SlgKvkInfoResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgKvkInfoResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgKvkInfoResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgKvkInfoResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgKvkInfoResp;

            /**
             * Decodes a SlgKvkInfoResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgKvkInfoResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgKvkInfoResp;

            /**
             * Verifies a SlgKvkInfoResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgKvkInfoResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgKvkInfoResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgKvkInfoResp;

            /**
             * Creates a plain object from a SlgKvkInfoResp message. Also converts values to other types if specified.
             * @param message SlgKvkInfoResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgKvkInfoResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgKvkInfoResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgKvkInfoResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgKvkEnterReq. */
        interface ISlgKvkEnterReq {
        }

        /** Represents a SlgKvkEnterReq. */
        class SlgKvkEnterReq implements ISlgKvkEnterReq {

            /**
             * Constructs a new SlgKvkEnterReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgKvkEnterReq);

            /**
             * Creates a new SlgKvkEnterReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgKvkEnterReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgKvkEnterReq): simplegoactor.client.SlgKvkEnterReq;

            /**
             * Encodes the specified SlgKvkEnterReq message. Does not implicitly {@link simplegoactor.client.SlgKvkEnterReq.verify|verify} messages.
             * @param message SlgKvkEnterReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgKvkEnterReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgKvkEnterReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgKvkEnterReq.verify|verify} messages.
             * @param message SlgKvkEnterReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgKvkEnterReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgKvkEnterReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgKvkEnterReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgKvkEnterReq;

            /**
             * Decodes a SlgKvkEnterReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgKvkEnterReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgKvkEnterReq;

            /**
             * Verifies a SlgKvkEnterReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgKvkEnterReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgKvkEnterReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgKvkEnterReq;

            /**
             * Creates a plain object from a SlgKvkEnterReq message. Also converts values to other types if specified.
             * @param message SlgKvkEnterReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgKvkEnterReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgKvkEnterReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgKvkEnterReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgKvkEnterResp. */
        interface ISlgKvkEnterResp {

            /** SlgKvkEnterResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgKvkEnterResp kvk_server_id */
            kvk_server_id?: (number|null);

            /** SlgKvkEnterResp target_ws_url */
            target_ws_url?: (string|null);

            /** SlgKvkEnterResp transfer_token */
            transfer_token?: (string|null);

            /** SlgKvkEnterResp new_x */
            new_x?: (number|null);

            /** SlgKvkEnterResp new_y */
            new_y?: (number|null);
        }

        /** Represents a SlgKvkEnterResp. */
        class SlgKvkEnterResp implements ISlgKvkEnterResp {

            /**
             * Constructs a new SlgKvkEnterResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgKvkEnterResp);

            /** SlgKvkEnterResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgKvkEnterResp kvk_server_id. */
            public kvk_server_id: number;

            /** SlgKvkEnterResp target_ws_url. */
            public target_ws_url: string;

            /** SlgKvkEnterResp transfer_token. */
            public transfer_token: string;

            /** SlgKvkEnterResp new_x. */
            public new_x: number;

            /** SlgKvkEnterResp new_y. */
            public new_y: number;

            /**
             * Creates a new SlgKvkEnterResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgKvkEnterResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgKvkEnterResp): simplegoactor.client.SlgKvkEnterResp;

            /**
             * Encodes the specified SlgKvkEnterResp message. Does not implicitly {@link simplegoactor.client.SlgKvkEnterResp.verify|verify} messages.
             * @param message SlgKvkEnterResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgKvkEnterResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgKvkEnterResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgKvkEnterResp.verify|verify} messages.
             * @param message SlgKvkEnterResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgKvkEnterResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgKvkEnterResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgKvkEnterResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgKvkEnterResp;

            /**
             * Decodes a SlgKvkEnterResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgKvkEnterResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgKvkEnterResp;

            /**
             * Verifies a SlgKvkEnterResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgKvkEnterResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgKvkEnterResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgKvkEnterResp;

            /**
             * Creates a plain object from a SlgKvkEnterResp message. Also converts values to other types if specified.
             * @param message SlgKvkEnterResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgKvkEnterResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgKvkEnterResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgKvkEnterResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgKvkExitReq. */
        interface ISlgKvkExitReq {
        }

        /** Represents a SlgKvkExitReq. */
        class SlgKvkExitReq implements ISlgKvkExitReq {

            /**
             * Constructs a new SlgKvkExitReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgKvkExitReq);

            /**
             * Creates a new SlgKvkExitReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgKvkExitReq instance
             */
            public static create(properties?: simplegoactor.client.ISlgKvkExitReq): simplegoactor.client.SlgKvkExitReq;

            /**
             * Encodes the specified SlgKvkExitReq message. Does not implicitly {@link simplegoactor.client.SlgKvkExitReq.verify|verify} messages.
             * @param message SlgKvkExitReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgKvkExitReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgKvkExitReq message, length delimited. Does not implicitly {@link simplegoactor.client.SlgKvkExitReq.verify|verify} messages.
             * @param message SlgKvkExitReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgKvkExitReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgKvkExitReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgKvkExitReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgKvkExitReq;

            /**
             * Decodes a SlgKvkExitReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgKvkExitReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgKvkExitReq;

            /**
             * Verifies a SlgKvkExitReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgKvkExitReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgKvkExitReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgKvkExitReq;

            /**
             * Creates a plain object from a SlgKvkExitReq message. Also converts values to other types if specified.
             * @param message SlgKvkExitReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgKvkExitReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgKvkExitReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgKvkExitReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgKvkExitResp. */
        interface ISlgKvkExitResp {

            /** SlgKvkExitResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SlgKvkExitResp home_server_id */
            home_server_id?: (number|null);

            /** SlgKvkExitResp target_ws_url */
            target_ws_url?: (string|null);

            /** SlgKvkExitResp transfer_token */
            transfer_token?: (string|null);

            /** SlgKvkExitResp home_x */
            home_x?: (number|null);

            /** SlgKvkExitResp home_y */
            home_y?: (number|null);
        }

        /** Represents a SlgKvkExitResp. */
        class SlgKvkExitResp implements ISlgKvkExitResp {

            /**
             * Constructs a new SlgKvkExitResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgKvkExitResp);

            /** SlgKvkExitResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SlgKvkExitResp home_server_id. */
            public home_server_id: number;

            /** SlgKvkExitResp target_ws_url. */
            public target_ws_url: string;

            /** SlgKvkExitResp transfer_token. */
            public transfer_token: string;

            /** SlgKvkExitResp home_x. */
            public home_x: number;

            /** SlgKvkExitResp home_y. */
            public home_y: number;

            /**
             * Creates a new SlgKvkExitResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgKvkExitResp instance
             */
            public static create(properties?: simplegoactor.client.ISlgKvkExitResp): simplegoactor.client.SlgKvkExitResp;

            /**
             * Encodes the specified SlgKvkExitResp message. Does not implicitly {@link simplegoactor.client.SlgKvkExitResp.verify|verify} messages.
             * @param message SlgKvkExitResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgKvkExitResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgKvkExitResp message, length delimited. Does not implicitly {@link simplegoactor.client.SlgKvkExitResp.verify|verify} messages.
             * @param message SlgKvkExitResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgKvkExitResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgKvkExitResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgKvkExitResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgKvkExitResp;

            /**
             * Decodes a SlgKvkExitResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgKvkExitResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgKvkExitResp;

            /**
             * Verifies a SlgKvkExitResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgKvkExitResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgKvkExitResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgKvkExitResp;

            /**
             * Creates a plain object from a SlgKvkExitResp message. Also converts values to other types if specified.
             * @param message SlgKvkExitResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgKvkExitResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgKvkExitResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgKvkExitResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgKvkStatePush. */
        interface ISlgKvkStatePush {

            /** SlgKvkStatePush season_id */
            season_id?: (number|null);

            /** SlgKvkStatePush phase */
            phase?: (number|null);

            /** SlgKvkStatePush phase_end_time_ms */
            phase_end_time_ms?: (number|Long|null);

            /** SlgKvkStatePush notice */
            notice?: (string|null);

            /** SlgKvkStatePush sector_scores */
            sector_scores?: (simplegoactor.client.ISlgKvkSectorScore[]|null);
        }

        /** Represents a SlgKvkStatePush. */
        class SlgKvkStatePush implements ISlgKvkStatePush {

            /**
             * Constructs a new SlgKvkStatePush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgKvkStatePush);

            /** SlgKvkStatePush season_id. */
            public season_id: number;

            /** SlgKvkStatePush phase. */
            public phase: number;

            /** SlgKvkStatePush phase_end_time_ms. */
            public phase_end_time_ms: (number|Long);

            /** SlgKvkStatePush notice. */
            public notice: string;

            /** SlgKvkStatePush sector_scores. */
            public sector_scores: simplegoactor.client.ISlgKvkSectorScore[];

            /**
             * Creates a new SlgKvkStatePush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgKvkStatePush instance
             */
            public static create(properties?: simplegoactor.client.ISlgKvkStatePush): simplegoactor.client.SlgKvkStatePush;

            /**
             * Encodes the specified SlgKvkStatePush message. Does not implicitly {@link simplegoactor.client.SlgKvkStatePush.verify|verify} messages.
             * @param message SlgKvkStatePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgKvkStatePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgKvkStatePush message, length delimited. Does not implicitly {@link simplegoactor.client.SlgKvkStatePush.verify|verify} messages.
             * @param message SlgKvkStatePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgKvkStatePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgKvkStatePush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgKvkStatePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgKvkStatePush;

            /**
             * Decodes a SlgKvkStatePush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgKvkStatePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgKvkStatePush;

            /**
             * Verifies a SlgKvkStatePush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgKvkStatePush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgKvkStatePush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgKvkStatePush;

            /**
             * Creates a plain object from a SlgKvkStatePush message. Also converts values to other types if specified.
             * @param message SlgKvkStatePush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgKvkStatePush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgKvkStatePush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgKvkStatePush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgMigrateTargetSector. */
        interface ISlgMigrateTargetSector {

            /** SlgMigrateTargetSector sector_id */
            sector_id?: (number|null);

            /** SlgMigrateTargetSector sector_name */
            sector_name?: (string|null);

            /** SlgMigrateTargetSector status */
            status?: (number|null);

            /** SlgMigrateTargetSector allow_migrate_in */
            allow_migrate_in?: (boolean|null);

            /** SlgMigrateTargetSector has_role */
            has_role?: (boolean|null);

            /** SlgMigrateTargetSector registered_count */
            registered_count?: (number|null);
        }

        /** Represents a SlgMigrateTargetSector. */
        class SlgMigrateTargetSector implements ISlgMigrateTargetSector {

            /**
             * Constructs a new SlgMigrateTargetSector.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgMigrateTargetSector);

            /** SlgMigrateTargetSector sector_id. */
            public sector_id: number;

            /** SlgMigrateTargetSector sector_name. */
            public sector_name: string;

            /** SlgMigrateTargetSector status. */
            public status: number;

            /** SlgMigrateTargetSector allow_migrate_in. */
            public allow_migrate_in: boolean;

            /** SlgMigrateTargetSector has_role. */
            public has_role: boolean;

            /** SlgMigrateTargetSector registered_count. */
            public registered_count: number;

            /**
             * Creates a new SlgMigrateTargetSector instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgMigrateTargetSector instance
             */
            public static create(properties?: simplegoactor.client.ISlgMigrateTargetSector): simplegoactor.client.SlgMigrateTargetSector;

            /**
             * Encodes the specified SlgMigrateTargetSector message. Does not implicitly {@link simplegoactor.client.SlgMigrateTargetSector.verify|verify} messages.
             * @param message SlgMigrateTargetSector message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgMigrateTargetSector, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgMigrateTargetSector message, length delimited. Does not implicitly {@link simplegoactor.client.SlgMigrateTargetSector.verify|verify} messages.
             * @param message SlgMigrateTargetSector message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgMigrateTargetSector, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgMigrateTargetSector message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgMigrateTargetSector
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgMigrateTargetSector;

            /**
             * Decodes a SlgMigrateTargetSector message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgMigrateTargetSector
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgMigrateTargetSector;

            /**
             * Verifies a SlgMigrateTargetSector message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgMigrateTargetSector message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgMigrateTargetSector
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgMigrateTargetSector;

            /**
             * Creates a plain object from a SlgMigrateTargetSector message. Also converts values to other types if specified.
             * @param message SlgMigrateTargetSector
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgMigrateTargetSector, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgMigrateTargetSector to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgMigrateTargetSector
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SlgKvkSectorScore. */
        interface ISlgKvkSectorScore {

            /** SlgKvkSectorScore sector_id */
            sector_id?: (number|null);

            /** SlgKvkSectorScore sector_name */
            sector_name?: (string|null);

            /** SlgKvkSectorScore score */
            score?: (number|Long|null);

            /** SlgKvkSectorScore total_kills */
            total_kills?: (number|Long|null);
        }

        /** Represents a SlgKvkSectorScore. */
        class SlgKvkSectorScore implements ISlgKvkSectorScore {

            /**
             * Constructs a new SlgKvkSectorScore.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISlgKvkSectorScore);

            /** SlgKvkSectorScore sector_id. */
            public sector_id: number;

            /** SlgKvkSectorScore sector_name. */
            public sector_name: string;

            /** SlgKvkSectorScore score. */
            public score: (number|Long);

            /** SlgKvkSectorScore total_kills. */
            public total_kills: (number|Long);

            /**
             * Creates a new SlgKvkSectorScore instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SlgKvkSectorScore instance
             */
            public static create(properties?: simplegoactor.client.ISlgKvkSectorScore): simplegoactor.client.SlgKvkSectorScore;

            /**
             * Encodes the specified SlgKvkSectorScore message. Does not implicitly {@link simplegoactor.client.SlgKvkSectorScore.verify|verify} messages.
             * @param message SlgKvkSectorScore message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISlgKvkSectorScore, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SlgKvkSectorScore message, length delimited. Does not implicitly {@link simplegoactor.client.SlgKvkSectorScore.verify|verify} messages.
             * @param message SlgKvkSectorScore message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISlgKvkSectorScore, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SlgKvkSectorScore message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SlgKvkSectorScore
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SlgKvkSectorScore;

            /**
             * Decodes a SlgKvkSectorScore message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SlgKvkSectorScore
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SlgKvkSectorScore;

            /**
             * Verifies a SlgKvkSectorScore message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SlgKvkSectorScore message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SlgKvkSectorScore
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SlgKvkSectorScore;

            /**
             * Creates a plain object from a SlgKvkSectorScore message. Also converts values to other types if specified.
             * @param message SlgKvkSectorScore
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SlgKvkSectorScore, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SlgKvkSectorScore to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SlgKvkSectorScore
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceListReq. */
        interface IAllianceListReq {

            /** AllianceListReq keyword */
            keyword?: (string|null);
        }

        /** Represents an AllianceListReq. */
        class AllianceListReq implements IAllianceListReq {

            /**
             * Constructs a new AllianceListReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceListReq);

            /** AllianceListReq keyword. */
            public keyword: string;

            /**
             * Creates a new AllianceListReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceListReq instance
             */
            public static create(properties?: simplegoactor.client.IAllianceListReq): simplegoactor.client.AllianceListReq;

            /**
             * Encodes the specified AllianceListReq message. Does not implicitly {@link simplegoactor.client.AllianceListReq.verify|verify} messages.
             * @param message AllianceListReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceListReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceListReq message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceListReq.verify|verify} messages.
             * @param message AllianceListReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceListReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceListReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceListReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceListReq;

            /**
             * Decodes an AllianceListReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceListReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceListReq;

            /**
             * Verifies an AllianceListReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceListReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceListReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceListReq;

            /**
             * Creates a plain object from an AllianceListReq message. Also converts values to other types if specified.
             * @param message AllianceListReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceListReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceListReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceListReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceListResp. */
        interface IAllianceListResp {

            /** AllianceListResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** AllianceListResp alliances */
            alliances?: (simplegoactor.client.IAllianceBrief[]|null);
        }

        /** Represents an AllianceListResp. */
        class AllianceListResp implements IAllianceListResp {

            /**
             * Constructs a new AllianceListResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceListResp);

            /** AllianceListResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** AllianceListResp alliances. */
            public alliances: simplegoactor.client.IAllianceBrief[];

            /**
             * Creates a new AllianceListResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceListResp instance
             */
            public static create(properties?: simplegoactor.client.IAllianceListResp): simplegoactor.client.AllianceListResp;

            /**
             * Encodes the specified AllianceListResp message. Does not implicitly {@link simplegoactor.client.AllianceListResp.verify|verify} messages.
             * @param message AllianceListResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceListResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceListResp message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceListResp.verify|verify} messages.
             * @param message AllianceListResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceListResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceListResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceListResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceListResp;

            /**
             * Decodes an AllianceListResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceListResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceListResp;

            /**
             * Verifies an AllianceListResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceListResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceListResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceListResp;

            /**
             * Creates a plain object from an AllianceListResp message. Also converts values to other types if specified.
             * @param message AllianceListResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceListResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceListResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceListResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceInfoReq. */
        interface IAllianceInfoReq {
        }

        /** Represents an AllianceInfoReq. */
        class AllianceInfoReq implements IAllianceInfoReq {

            /**
             * Constructs a new AllianceInfoReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceInfoReq);

            /**
             * Creates a new AllianceInfoReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceInfoReq instance
             */
            public static create(properties?: simplegoactor.client.IAllianceInfoReq): simplegoactor.client.AllianceInfoReq;

            /**
             * Encodes the specified AllianceInfoReq message. Does not implicitly {@link simplegoactor.client.AllianceInfoReq.verify|verify} messages.
             * @param message AllianceInfoReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceInfoReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceInfoReq message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceInfoReq.verify|verify} messages.
             * @param message AllianceInfoReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceInfoReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceInfoReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceInfoReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceInfoReq;

            /**
             * Decodes an AllianceInfoReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceInfoReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceInfoReq;

            /**
             * Verifies an AllianceInfoReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceInfoReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceInfoReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceInfoReq;

            /**
             * Creates a plain object from an AllianceInfoReq message. Also converts values to other types if specified.
             * @param message AllianceInfoReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceInfoReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceInfoReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceInfoReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceInfoResp. */
        interface IAllianceInfoResp {

            /** AllianceInfoResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** AllianceInfoResp alliance */
            alliance?: (simplegoactor.client.IAllianceDetail|null);
        }

        /** Represents an AllianceInfoResp. */
        class AllianceInfoResp implements IAllianceInfoResp {

            /**
             * Constructs a new AllianceInfoResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceInfoResp);

            /** AllianceInfoResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** AllianceInfoResp alliance. */
            public alliance?: (simplegoactor.client.IAllianceDetail|null);

            /**
             * Creates a new AllianceInfoResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceInfoResp instance
             */
            public static create(properties?: simplegoactor.client.IAllianceInfoResp): simplegoactor.client.AllianceInfoResp;

            /**
             * Encodes the specified AllianceInfoResp message. Does not implicitly {@link simplegoactor.client.AllianceInfoResp.verify|verify} messages.
             * @param message AllianceInfoResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceInfoResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceInfoResp message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceInfoResp.verify|verify} messages.
             * @param message AllianceInfoResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceInfoResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceInfoResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceInfoResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceInfoResp;

            /**
             * Decodes an AllianceInfoResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceInfoResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceInfoResp;

            /**
             * Verifies an AllianceInfoResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceInfoResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceInfoResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceInfoResp;

            /**
             * Creates a plain object from an AllianceInfoResp message. Also converts values to other types if specified.
             * @param message AllianceInfoResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceInfoResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceInfoResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceInfoResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceCreateReq. */
        interface IAllianceCreateReq {

            /** AllianceCreateReq name */
            name?: (string|null);

            /** AllianceCreateReq tag */
            tag?: (string|null);

            /** AllianceCreateReq notice */
            notice?: (string|null);
        }

        /** Represents an AllianceCreateReq. */
        class AllianceCreateReq implements IAllianceCreateReq {

            /**
             * Constructs a new AllianceCreateReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceCreateReq);

            /** AllianceCreateReq name. */
            public name: string;

            /** AllianceCreateReq tag. */
            public tag: string;

            /** AllianceCreateReq notice. */
            public notice: string;

            /**
             * Creates a new AllianceCreateReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceCreateReq instance
             */
            public static create(properties?: simplegoactor.client.IAllianceCreateReq): simplegoactor.client.AllianceCreateReq;

            /**
             * Encodes the specified AllianceCreateReq message. Does not implicitly {@link simplegoactor.client.AllianceCreateReq.verify|verify} messages.
             * @param message AllianceCreateReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceCreateReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceCreateReq message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceCreateReq.verify|verify} messages.
             * @param message AllianceCreateReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceCreateReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceCreateReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceCreateReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceCreateReq;

            /**
             * Decodes an AllianceCreateReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceCreateReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceCreateReq;

            /**
             * Verifies an AllianceCreateReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceCreateReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceCreateReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceCreateReq;

            /**
             * Creates a plain object from an AllianceCreateReq message. Also converts values to other types if specified.
             * @param message AllianceCreateReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceCreateReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceCreateReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceCreateReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceCreateResp. */
        interface IAllianceCreateResp {

            /** AllianceCreateResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** AllianceCreateResp alliance */
            alliance?: (simplegoactor.client.IAllianceDetail|null);
        }

        /** Represents an AllianceCreateResp. */
        class AllianceCreateResp implements IAllianceCreateResp {

            /**
             * Constructs a new AllianceCreateResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceCreateResp);

            /** AllianceCreateResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** AllianceCreateResp alliance. */
            public alliance?: (simplegoactor.client.IAllianceDetail|null);

            /**
             * Creates a new AllianceCreateResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceCreateResp instance
             */
            public static create(properties?: simplegoactor.client.IAllianceCreateResp): simplegoactor.client.AllianceCreateResp;

            /**
             * Encodes the specified AllianceCreateResp message. Does not implicitly {@link simplegoactor.client.AllianceCreateResp.verify|verify} messages.
             * @param message AllianceCreateResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceCreateResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceCreateResp message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceCreateResp.verify|verify} messages.
             * @param message AllianceCreateResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceCreateResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceCreateResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceCreateResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceCreateResp;

            /**
             * Decodes an AllianceCreateResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceCreateResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceCreateResp;

            /**
             * Verifies an AllianceCreateResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceCreateResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceCreateResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceCreateResp;

            /**
             * Creates a plain object from an AllianceCreateResp message. Also converts values to other types if specified.
             * @param message AllianceCreateResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceCreateResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceCreateResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceCreateResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceApplyReq. */
        interface IAllianceApplyReq {

            /** AllianceApplyReq alliance_id */
            alliance_id?: (number|Long|null);

            /** AllianceApplyReq message */
            message?: (string|null);
        }

        /** Represents an AllianceApplyReq. */
        class AllianceApplyReq implements IAllianceApplyReq {

            /**
             * Constructs a new AllianceApplyReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceApplyReq);

            /** AllianceApplyReq alliance_id. */
            public alliance_id: (number|Long);

            /** AllianceApplyReq message. */
            public message: string;

            /**
             * Creates a new AllianceApplyReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceApplyReq instance
             */
            public static create(properties?: simplegoactor.client.IAllianceApplyReq): simplegoactor.client.AllianceApplyReq;

            /**
             * Encodes the specified AllianceApplyReq message. Does not implicitly {@link simplegoactor.client.AllianceApplyReq.verify|verify} messages.
             * @param message AllianceApplyReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceApplyReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceApplyReq message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceApplyReq.verify|verify} messages.
             * @param message AllianceApplyReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceApplyReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceApplyReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceApplyReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceApplyReq;

            /**
             * Decodes an AllianceApplyReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceApplyReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceApplyReq;

            /**
             * Verifies an AllianceApplyReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceApplyReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceApplyReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceApplyReq;

            /**
             * Creates a plain object from an AllianceApplyReq message. Also converts values to other types if specified.
             * @param message AllianceApplyReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceApplyReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceApplyReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceApplyReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceApplyResp. */
        interface IAllianceApplyResp {

            /** AllianceApplyResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** AllianceApplyResp joined_direct */
            joined_direct?: (boolean|null);
        }

        /** Represents an AllianceApplyResp. */
        class AllianceApplyResp implements IAllianceApplyResp {

            /**
             * Constructs a new AllianceApplyResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceApplyResp);

            /** AllianceApplyResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** AllianceApplyResp joined_direct. */
            public joined_direct: boolean;

            /**
             * Creates a new AllianceApplyResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceApplyResp instance
             */
            public static create(properties?: simplegoactor.client.IAllianceApplyResp): simplegoactor.client.AllianceApplyResp;

            /**
             * Encodes the specified AllianceApplyResp message. Does not implicitly {@link simplegoactor.client.AllianceApplyResp.verify|verify} messages.
             * @param message AllianceApplyResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceApplyResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceApplyResp message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceApplyResp.verify|verify} messages.
             * @param message AllianceApplyResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceApplyResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceApplyResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceApplyResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceApplyResp;

            /**
             * Decodes an AllianceApplyResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceApplyResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceApplyResp;

            /**
             * Verifies an AllianceApplyResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceApplyResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceApplyResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceApplyResp;

            /**
             * Creates a plain object from an AllianceApplyResp message. Also converts values to other types if specified.
             * @param message AllianceApplyResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceApplyResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceApplyResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceApplyResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceApproveReq. */
        interface IAllianceApproveReq {

            /** AllianceApproveReq applicant_player_id */
            applicant_player_id?: (number|Long|null);

            /** AllianceApproveReq approve */
            approve?: (boolean|null);
        }

        /** Represents an AllianceApproveReq. */
        class AllianceApproveReq implements IAllianceApproveReq {

            /**
             * Constructs a new AllianceApproveReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceApproveReq);

            /** AllianceApproveReq applicant_player_id. */
            public applicant_player_id: (number|Long);

            /** AllianceApproveReq approve. */
            public approve: boolean;

            /**
             * Creates a new AllianceApproveReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceApproveReq instance
             */
            public static create(properties?: simplegoactor.client.IAllianceApproveReq): simplegoactor.client.AllianceApproveReq;

            /**
             * Encodes the specified AllianceApproveReq message. Does not implicitly {@link simplegoactor.client.AllianceApproveReq.verify|verify} messages.
             * @param message AllianceApproveReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceApproveReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceApproveReq message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceApproveReq.verify|verify} messages.
             * @param message AllianceApproveReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceApproveReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceApproveReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceApproveReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceApproveReq;

            /**
             * Decodes an AllianceApproveReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceApproveReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceApproveReq;

            /**
             * Verifies an AllianceApproveReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceApproveReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceApproveReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceApproveReq;

            /**
             * Creates a plain object from an AllianceApproveReq message. Also converts values to other types if specified.
             * @param message AllianceApproveReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceApproveReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceApproveReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceApproveReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceApproveResp. */
        interface IAllianceApproveResp {

            /** AllianceApproveResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** AllianceApproveResp alliance */
            alliance?: (simplegoactor.client.IAllianceDetail|null);
        }

        /** Represents an AllianceApproveResp. */
        class AllianceApproveResp implements IAllianceApproveResp {

            /**
             * Constructs a new AllianceApproveResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceApproveResp);

            /** AllianceApproveResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** AllianceApproveResp alliance. */
            public alliance?: (simplegoactor.client.IAllianceDetail|null);

            /**
             * Creates a new AllianceApproveResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceApproveResp instance
             */
            public static create(properties?: simplegoactor.client.IAllianceApproveResp): simplegoactor.client.AllianceApproveResp;

            /**
             * Encodes the specified AllianceApproveResp message. Does not implicitly {@link simplegoactor.client.AllianceApproveResp.verify|verify} messages.
             * @param message AllianceApproveResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceApproveResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceApproveResp message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceApproveResp.verify|verify} messages.
             * @param message AllianceApproveResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceApproveResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceApproveResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceApproveResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceApproveResp;

            /**
             * Decodes an AllianceApproveResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceApproveResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceApproveResp;

            /**
             * Verifies an AllianceApproveResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceApproveResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceApproveResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceApproveResp;

            /**
             * Creates a plain object from an AllianceApproveResp message. Also converts values to other types if specified.
             * @param message AllianceApproveResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceApproveResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceApproveResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceApproveResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceLeaveOrKickReq. */
        interface IAllianceLeaveOrKickReq {

            /** AllianceLeaveOrKickReq target_player_id */
            target_player_id?: (number|Long|null);
        }

        /** Represents an AllianceLeaveOrKickReq. */
        class AllianceLeaveOrKickReq implements IAllianceLeaveOrKickReq {

            /**
             * Constructs a new AllianceLeaveOrKickReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceLeaveOrKickReq);

            /** AllianceLeaveOrKickReq target_player_id. */
            public target_player_id: (number|Long);

            /**
             * Creates a new AllianceLeaveOrKickReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceLeaveOrKickReq instance
             */
            public static create(properties?: simplegoactor.client.IAllianceLeaveOrKickReq): simplegoactor.client.AllianceLeaveOrKickReq;

            /**
             * Encodes the specified AllianceLeaveOrKickReq message. Does not implicitly {@link simplegoactor.client.AllianceLeaveOrKickReq.verify|verify} messages.
             * @param message AllianceLeaveOrKickReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceLeaveOrKickReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceLeaveOrKickReq message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceLeaveOrKickReq.verify|verify} messages.
             * @param message AllianceLeaveOrKickReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceLeaveOrKickReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceLeaveOrKickReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceLeaveOrKickReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceLeaveOrKickReq;

            /**
             * Decodes an AllianceLeaveOrKickReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceLeaveOrKickReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceLeaveOrKickReq;

            /**
             * Verifies an AllianceLeaveOrKickReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceLeaveOrKickReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceLeaveOrKickReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceLeaveOrKickReq;

            /**
             * Creates a plain object from an AllianceLeaveOrKickReq message. Also converts values to other types if specified.
             * @param message AllianceLeaveOrKickReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceLeaveOrKickReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceLeaveOrKickReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceLeaveOrKickReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceLeaveOrKickResp. */
        interface IAllianceLeaveOrKickResp {

            /** AllianceLeaveOrKickResp code */
            code?: (simplegoactor.client.ErrorCode|null);
        }

        /** Represents an AllianceLeaveOrKickResp. */
        class AllianceLeaveOrKickResp implements IAllianceLeaveOrKickResp {

            /**
             * Constructs a new AllianceLeaveOrKickResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceLeaveOrKickResp);

            /** AllianceLeaveOrKickResp code. */
            public code: simplegoactor.client.ErrorCode;

            /**
             * Creates a new AllianceLeaveOrKickResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceLeaveOrKickResp instance
             */
            public static create(properties?: simplegoactor.client.IAllianceLeaveOrKickResp): simplegoactor.client.AllianceLeaveOrKickResp;

            /**
             * Encodes the specified AllianceLeaveOrKickResp message. Does not implicitly {@link simplegoactor.client.AllianceLeaveOrKickResp.verify|verify} messages.
             * @param message AllianceLeaveOrKickResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceLeaveOrKickResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceLeaveOrKickResp message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceLeaveOrKickResp.verify|verify} messages.
             * @param message AllianceLeaveOrKickResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceLeaveOrKickResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceLeaveOrKickResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceLeaveOrKickResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceLeaveOrKickResp;

            /**
             * Decodes an AllianceLeaveOrKickResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceLeaveOrKickResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceLeaveOrKickResp;

            /**
             * Verifies an AllianceLeaveOrKickResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceLeaveOrKickResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceLeaveOrKickResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceLeaveOrKickResp;

            /**
             * Creates a plain object from an AllianceLeaveOrKickResp message. Also converts values to other types if specified.
             * @param message AllianceLeaveOrKickResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceLeaveOrKickResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceLeaveOrKickResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceLeaveOrKickResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceSetRankReq. */
        interface IAllianceSetRankReq {

            /** AllianceSetRankReq target_player_id */
            target_player_id?: (number|Long|null);

            /** AllianceSetRankReq rank */
            rank?: (number|null);

            /** AllianceSetRankReq official_type */
            official_type?: (number|null);
        }

        /** Represents an AllianceSetRankReq. */
        class AllianceSetRankReq implements IAllianceSetRankReq {

            /**
             * Constructs a new AllianceSetRankReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceSetRankReq);

            /** AllianceSetRankReq target_player_id. */
            public target_player_id: (number|Long);

            /** AllianceSetRankReq rank. */
            public rank: number;

            /** AllianceSetRankReq official_type. */
            public official_type: number;

            /**
             * Creates a new AllianceSetRankReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceSetRankReq instance
             */
            public static create(properties?: simplegoactor.client.IAllianceSetRankReq): simplegoactor.client.AllianceSetRankReq;

            /**
             * Encodes the specified AllianceSetRankReq message. Does not implicitly {@link simplegoactor.client.AllianceSetRankReq.verify|verify} messages.
             * @param message AllianceSetRankReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceSetRankReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceSetRankReq message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceSetRankReq.verify|verify} messages.
             * @param message AllianceSetRankReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceSetRankReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceSetRankReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceSetRankReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceSetRankReq;

            /**
             * Decodes an AllianceSetRankReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceSetRankReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceSetRankReq;

            /**
             * Verifies an AllianceSetRankReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceSetRankReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceSetRankReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceSetRankReq;

            /**
             * Creates a plain object from an AllianceSetRankReq message. Also converts values to other types if specified.
             * @param message AllianceSetRankReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceSetRankReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceSetRankReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceSetRankReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceSetRankResp. */
        interface IAllianceSetRankResp {

            /** AllianceSetRankResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** AllianceSetRankResp alliance */
            alliance?: (simplegoactor.client.IAllianceDetail|null);
        }

        /** Represents an AllianceSetRankResp. */
        class AllianceSetRankResp implements IAllianceSetRankResp {

            /**
             * Constructs a new AllianceSetRankResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceSetRankResp);

            /** AllianceSetRankResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** AllianceSetRankResp alliance. */
            public alliance?: (simplegoactor.client.IAllianceDetail|null);

            /**
             * Creates a new AllianceSetRankResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceSetRankResp instance
             */
            public static create(properties?: simplegoactor.client.IAllianceSetRankResp): simplegoactor.client.AllianceSetRankResp;

            /**
             * Encodes the specified AllianceSetRankResp message. Does not implicitly {@link simplegoactor.client.AllianceSetRankResp.verify|verify} messages.
             * @param message AllianceSetRankResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceSetRankResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceSetRankResp message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceSetRankResp.verify|verify} messages.
             * @param message AllianceSetRankResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceSetRankResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceSetRankResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceSetRankResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceSetRankResp;

            /**
             * Decodes an AllianceSetRankResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceSetRankResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceSetRankResp;

            /**
             * Verifies an AllianceSetRankResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceSetRankResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceSetRankResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceSetRankResp;

            /**
             * Creates a plain object from an AllianceSetRankResp message. Also converts values to other types if specified.
             * @param message AllianceSetRankResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceSetRankResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceSetRankResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceSetRankResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceHelpListReq. */
        interface IAllianceHelpListReq {
        }

        /** Represents an AllianceHelpListReq. */
        class AllianceHelpListReq implements IAllianceHelpListReq {

            /**
             * Constructs a new AllianceHelpListReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceHelpListReq);

            /**
             * Creates a new AllianceHelpListReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceHelpListReq instance
             */
            public static create(properties?: simplegoactor.client.IAllianceHelpListReq): simplegoactor.client.AllianceHelpListReq;

            /**
             * Encodes the specified AllianceHelpListReq message. Does not implicitly {@link simplegoactor.client.AllianceHelpListReq.verify|verify} messages.
             * @param message AllianceHelpListReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceHelpListReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceHelpListReq message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceHelpListReq.verify|verify} messages.
             * @param message AllianceHelpListReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceHelpListReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceHelpListReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceHelpListReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceHelpListReq;

            /**
             * Decodes an AllianceHelpListReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceHelpListReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceHelpListReq;

            /**
             * Verifies an AllianceHelpListReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceHelpListReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceHelpListReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceHelpListReq;

            /**
             * Creates a plain object from an AllianceHelpListReq message. Also converts values to other types if specified.
             * @param message AllianceHelpListReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceHelpListReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceHelpListReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceHelpListReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceHelpListResp. */
        interface IAllianceHelpListResp {

            /** AllianceHelpListResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** AllianceHelpListResp items */
            items?: (simplegoactor.client.IAllianceHelpItem[]|null);
        }

        /** Represents an AllianceHelpListResp. */
        class AllianceHelpListResp implements IAllianceHelpListResp {

            /**
             * Constructs a new AllianceHelpListResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceHelpListResp);

            /** AllianceHelpListResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** AllianceHelpListResp items. */
            public items: simplegoactor.client.IAllianceHelpItem[];

            /**
             * Creates a new AllianceHelpListResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceHelpListResp instance
             */
            public static create(properties?: simplegoactor.client.IAllianceHelpListResp): simplegoactor.client.AllianceHelpListResp;

            /**
             * Encodes the specified AllianceHelpListResp message. Does not implicitly {@link simplegoactor.client.AllianceHelpListResp.verify|verify} messages.
             * @param message AllianceHelpListResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceHelpListResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceHelpListResp message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceHelpListResp.verify|verify} messages.
             * @param message AllianceHelpListResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceHelpListResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceHelpListResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceHelpListResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceHelpListResp;

            /**
             * Decodes an AllianceHelpListResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceHelpListResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceHelpListResp;

            /**
             * Verifies an AllianceHelpListResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceHelpListResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceHelpListResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceHelpListResp;

            /**
             * Creates a plain object from an AllianceHelpListResp message. Also converts values to other types if specified.
             * @param message AllianceHelpListResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceHelpListResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceHelpListResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceHelpListResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceHelpRequestReq. */
        interface IAllianceHelpRequestReq {

            /** AllianceHelpRequestReq queue_id */
            queue_id?: (string|null);
        }

        /** Represents an AllianceHelpRequestReq. */
        class AllianceHelpRequestReq implements IAllianceHelpRequestReq {

            /**
             * Constructs a new AllianceHelpRequestReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceHelpRequestReq);

            /** AllianceHelpRequestReq queue_id. */
            public queue_id: string;

            /**
             * Creates a new AllianceHelpRequestReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceHelpRequestReq instance
             */
            public static create(properties?: simplegoactor.client.IAllianceHelpRequestReq): simplegoactor.client.AllianceHelpRequestReq;

            /**
             * Encodes the specified AllianceHelpRequestReq message. Does not implicitly {@link simplegoactor.client.AllianceHelpRequestReq.verify|verify} messages.
             * @param message AllianceHelpRequestReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceHelpRequestReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceHelpRequestReq message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceHelpRequestReq.verify|verify} messages.
             * @param message AllianceHelpRequestReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceHelpRequestReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceHelpRequestReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceHelpRequestReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceHelpRequestReq;

            /**
             * Decodes an AllianceHelpRequestReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceHelpRequestReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceHelpRequestReq;

            /**
             * Verifies an AllianceHelpRequestReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceHelpRequestReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceHelpRequestReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceHelpRequestReq;

            /**
             * Creates a plain object from an AllianceHelpRequestReq message. Also converts values to other types if specified.
             * @param message AllianceHelpRequestReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceHelpRequestReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceHelpRequestReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceHelpRequestReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceHelpRequestResp. */
        interface IAllianceHelpRequestResp {

            /** AllianceHelpRequestResp code */
            code?: (simplegoactor.client.ErrorCode|null);
        }

        /** Represents an AllianceHelpRequestResp. */
        class AllianceHelpRequestResp implements IAllianceHelpRequestResp {

            /**
             * Constructs a new AllianceHelpRequestResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceHelpRequestResp);

            /** AllianceHelpRequestResp code. */
            public code: simplegoactor.client.ErrorCode;

            /**
             * Creates a new AllianceHelpRequestResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceHelpRequestResp instance
             */
            public static create(properties?: simplegoactor.client.IAllianceHelpRequestResp): simplegoactor.client.AllianceHelpRequestResp;

            /**
             * Encodes the specified AllianceHelpRequestResp message. Does not implicitly {@link simplegoactor.client.AllianceHelpRequestResp.verify|verify} messages.
             * @param message AllianceHelpRequestResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceHelpRequestResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceHelpRequestResp message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceHelpRequestResp.verify|verify} messages.
             * @param message AllianceHelpRequestResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceHelpRequestResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceHelpRequestResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceHelpRequestResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceHelpRequestResp;

            /**
             * Decodes an AllianceHelpRequestResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceHelpRequestResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceHelpRequestResp;

            /**
             * Verifies an AllianceHelpRequestResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceHelpRequestResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceHelpRequestResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceHelpRequestResp;

            /**
             * Creates a plain object from an AllianceHelpRequestResp message. Also converts values to other types if specified.
             * @param message AllianceHelpRequestResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceHelpRequestResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceHelpRequestResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceHelpRequestResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceHelpClickReq. */
        interface IAllianceHelpClickReq {
        }

        /** Represents an AllianceHelpClickReq. */
        class AllianceHelpClickReq implements IAllianceHelpClickReq {

            /**
             * Constructs a new AllianceHelpClickReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceHelpClickReq);

            /**
             * Creates a new AllianceHelpClickReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceHelpClickReq instance
             */
            public static create(properties?: simplegoactor.client.IAllianceHelpClickReq): simplegoactor.client.AllianceHelpClickReq;

            /**
             * Encodes the specified AllianceHelpClickReq message. Does not implicitly {@link simplegoactor.client.AllianceHelpClickReq.verify|verify} messages.
             * @param message AllianceHelpClickReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceHelpClickReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceHelpClickReq message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceHelpClickReq.verify|verify} messages.
             * @param message AllianceHelpClickReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceHelpClickReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceHelpClickReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceHelpClickReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceHelpClickReq;

            /**
             * Decodes an AllianceHelpClickReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceHelpClickReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceHelpClickReq;

            /**
             * Verifies an AllianceHelpClickReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceHelpClickReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceHelpClickReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceHelpClickReq;

            /**
             * Creates a plain object from an AllianceHelpClickReq message. Also converts values to other types if specified.
             * @param message AllianceHelpClickReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceHelpClickReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceHelpClickReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceHelpClickReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceHelpClickResp. */
        interface IAllianceHelpClickResp {

            /** AllianceHelpClickResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** AllianceHelpClickResp helped_count */
            helped_count?: (number|null);
        }

        /** Represents an AllianceHelpClickResp. */
        class AllianceHelpClickResp implements IAllianceHelpClickResp {

            /**
             * Constructs a new AllianceHelpClickResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceHelpClickResp);

            /** AllianceHelpClickResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** AllianceHelpClickResp helped_count. */
            public helped_count: number;

            /**
             * Creates a new AllianceHelpClickResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceHelpClickResp instance
             */
            public static create(properties?: simplegoactor.client.IAllianceHelpClickResp): simplegoactor.client.AllianceHelpClickResp;

            /**
             * Encodes the specified AllianceHelpClickResp message. Does not implicitly {@link simplegoactor.client.AllianceHelpClickResp.verify|verify} messages.
             * @param message AllianceHelpClickResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceHelpClickResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceHelpClickResp message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceHelpClickResp.verify|verify} messages.
             * @param message AllianceHelpClickResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceHelpClickResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceHelpClickResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceHelpClickResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceHelpClickResp;

            /**
             * Decodes an AllianceHelpClickResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceHelpClickResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceHelpClickResp;

            /**
             * Verifies an AllianceHelpClickResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceHelpClickResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceHelpClickResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceHelpClickResp;

            /**
             * Creates a plain object from an AllianceHelpClickResp message. Also converts values to other types if specified.
             * @param message AllianceHelpClickResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceHelpClickResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceHelpClickResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceHelpClickResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceTechDonateReq. */
        interface IAllianceTechDonateReq {

            /** AllianceTechDonateReq tech_id */
            tech_id?: (number|null);

            /** AllianceTechDonateReq res_type */
            res_type?: (number|null);
        }

        /** Represents an AllianceTechDonateReq. */
        class AllianceTechDonateReq implements IAllianceTechDonateReq {

            /**
             * Constructs a new AllianceTechDonateReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceTechDonateReq);

            /** AllianceTechDonateReq tech_id. */
            public tech_id: number;

            /** AllianceTechDonateReq res_type. */
            public res_type: number;

            /**
             * Creates a new AllianceTechDonateReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceTechDonateReq instance
             */
            public static create(properties?: simplegoactor.client.IAllianceTechDonateReq): simplegoactor.client.AllianceTechDonateReq;

            /**
             * Encodes the specified AllianceTechDonateReq message. Does not implicitly {@link simplegoactor.client.AllianceTechDonateReq.verify|verify} messages.
             * @param message AllianceTechDonateReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceTechDonateReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceTechDonateReq message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceTechDonateReq.verify|verify} messages.
             * @param message AllianceTechDonateReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceTechDonateReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceTechDonateReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceTechDonateReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceTechDonateReq;

            /**
             * Decodes an AllianceTechDonateReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceTechDonateReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceTechDonateReq;

            /**
             * Verifies an AllianceTechDonateReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceTechDonateReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceTechDonateReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceTechDonateReq;

            /**
             * Creates a plain object from an AllianceTechDonateReq message. Also converts values to other types if specified.
             * @param message AllianceTechDonateReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceTechDonateReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceTechDonateReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceTechDonateReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceTechDonateResp. */
        interface IAllianceTechDonateResp {

            /** AllianceTechDonateResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** AllianceTechDonateResp tech_levels */
            tech_levels?: ({ [k: string]: number }|null);

            /** AllianceTechDonateResp tech_exp */
            tech_exp?: ({ [k: string]: (number|Long) }|null);
        }

        /** Represents an AllianceTechDonateResp. */
        class AllianceTechDonateResp implements IAllianceTechDonateResp {

            /**
             * Constructs a new AllianceTechDonateResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceTechDonateResp);

            /** AllianceTechDonateResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** AllianceTechDonateResp tech_levels. */
            public tech_levels: { [k: string]: number };

            /** AllianceTechDonateResp tech_exp. */
            public tech_exp: { [k: string]: (number|Long) };

            /**
             * Creates a new AllianceTechDonateResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceTechDonateResp instance
             */
            public static create(properties?: simplegoactor.client.IAllianceTechDonateResp): simplegoactor.client.AllianceTechDonateResp;

            /**
             * Encodes the specified AllianceTechDonateResp message. Does not implicitly {@link simplegoactor.client.AllianceTechDonateResp.verify|verify} messages.
             * @param message AllianceTechDonateResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceTechDonateResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceTechDonateResp message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceTechDonateResp.verify|verify} messages.
             * @param message AllianceTechDonateResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceTechDonateResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceTechDonateResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceTechDonateResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceTechDonateResp;

            /**
             * Decodes an AllianceTechDonateResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceTechDonateResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceTechDonateResp;

            /**
             * Verifies an AllianceTechDonateResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceTechDonateResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceTechDonateResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceTechDonateResp;

            /**
             * Creates a plain object from an AllianceTechDonateResp message. Also converts values to other types if specified.
             * @param message AllianceTechDonateResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceTechDonateResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceTechDonateResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceTechDonateResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceFlagBuildReq. */
        interface IAllianceFlagBuildReq {

            /** AllianceFlagBuildReq obj_type */
            obj_type?: (simplegoactor.client.SlgMapObjType|null);

            /** AllianceFlagBuildReq x */
            x?: (number|null);

            /** AllianceFlagBuildReq y */
            y?: (number|null);
        }

        /** Represents an AllianceFlagBuildReq. */
        class AllianceFlagBuildReq implements IAllianceFlagBuildReq {

            /**
             * Constructs a new AllianceFlagBuildReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceFlagBuildReq);

            /** AllianceFlagBuildReq obj_type. */
            public obj_type: simplegoactor.client.SlgMapObjType;

            /** AllianceFlagBuildReq x. */
            public x: number;

            /** AllianceFlagBuildReq y. */
            public y: number;

            /**
             * Creates a new AllianceFlagBuildReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceFlagBuildReq instance
             */
            public static create(properties?: simplegoactor.client.IAllianceFlagBuildReq): simplegoactor.client.AllianceFlagBuildReq;

            /**
             * Encodes the specified AllianceFlagBuildReq message. Does not implicitly {@link simplegoactor.client.AllianceFlagBuildReq.verify|verify} messages.
             * @param message AllianceFlagBuildReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceFlagBuildReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceFlagBuildReq message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceFlagBuildReq.verify|verify} messages.
             * @param message AllianceFlagBuildReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceFlagBuildReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceFlagBuildReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceFlagBuildReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceFlagBuildReq;

            /**
             * Decodes an AllianceFlagBuildReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceFlagBuildReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceFlagBuildReq;

            /**
             * Verifies an AllianceFlagBuildReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceFlagBuildReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceFlagBuildReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceFlagBuildReq;

            /**
             * Creates a plain object from an AllianceFlagBuildReq message. Also converts values to other types if specified.
             * @param message AllianceFlagBuildReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceFlagBuildReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceFlagBuildReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceFlagBuildReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceFlagBuildResp. */
        interface IAllianceFlagBuildResp {

            /** AllianceFlagBuildResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** AllianceFlagBuildResp obj_id */
            obj_id?: (number|Long|null);
        }

        /** Represents an AllianceFlagBuildResp. */
        class AllianceFlagBuildResp implements IAllianceFlagBuildResp {

            /**
             * Constructs a new AllianceFlagBuildResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceFlagBuildResp);

            /** AllianceFlagBuildResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** AllianceFlagBuildResp obj_id. */
            public obj_id: (number|Long);

            /**
             * Creates a new AllianceFlagBuildResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceFlagBuildResp instance
             */
            public static create(properties?: simplegoactor.client.IAllianceFlagBuildResp): simplegoactor.client.AllianceFlagBuildResp;

            /**
             * Encodes the specified AllianceFlagBuildResp message. Does not implicitly {@link simplegoactor.client.AllianceFlagBuildResp.verify|verify} messages.
             * @param message AllianceFlagBuildResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceFlagBuildResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceFlagBuildResp message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceFlagBuildResp.verify|verify} messages.
             * @param message AllianceFlagBuildResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceFlagBuildResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceFlagBuildResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceFlagBuildResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceFlagBuildResp;

            /**
             * Decodes an AllianceFlagBuildResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceFlagBuildResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceFlagBuildResp;

            /**
             * Verifies an AllianceFlagBuildResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceFlagBuildResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceFlagBuildResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceFlagBuildResp;

            /**
             * Creates a plain object from an AllianceFlagBuildResp message. Also converts values to other types if specified.
             * @param message AllianceFlagBuildResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceFlagBuildResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceFlagBuildResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceFlagBuildResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceUpdatePush. */
        interface IAllianceUpdatePush {

            /** AllianceUpdatePush event_type */
            event_type?: (number|null);

            /** AllianceUpdatePush notice */
            notice?: (string|null);

            /** AllianceUpdatePush alliance */
            alliance?: (simplegoactor.client.IAllianceDetail|null);
        }

        /** Represents an AllianceUpdatePush. */
        class AllianceUpdatePush implements IAllianceUpdatePush {

            /**
             * Constructs a new AllianceUpdatePush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceUpdatePush);

            /** AllianceUpdatePush event_type. */
            public event_type: number;

            /** AllianceUpdatePush notice. */
            public notice: string;

            /** AllianceUpdatePush alliance. */
            public alliance?: (simplegoactor.client.IAllianceDetail|null);

            /**
             * Creates a new AllianceUpdatePush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceUpdatePush instance
             */
            public static create(properties?: simplegoactor.client.IAllianceUpdatePush): simplegoactor.client.AllianceUpdatePush;

            /**
             * Encodes the specified AllianceUpdatePush message. Does not implicitly {@link simplegoactor.client.AllianceUpdatePush.verify|verify} messages.
             * @param message AllianceUpdatePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceUpdatePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceUpdatePush message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceUpdatePush.verify|verify} messages.
             * @param message AllianceUpdatePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceUpdatePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceUpdatePush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceUpdatePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceUpdatePush;

            /**
             * Decodes an AllianceUpdatePush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceUpdatePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceUpdatePush;

            /**
             * Verifies an AllianceUpdatePush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceUpdatePush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceUpdatePush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceUpdatePush;

            /**
             * Creates a plain object from an AllianceUpdatePush message. Also converts values to other types if specified.
             * @param message AllianceUpdatePush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceUpdatePush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceUpdatePush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceUpdatePush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceBrief. */
        interface IAllianceBrief {

            /** AllianceBrief alliance_id */
            alliance_id?: (number|Long|null);

            /** AllianceBrief sector_id */
            sector_id?: (number|null);

            /** AllianceBrief name */
            name?: (string|null);

            /** AllianceBrief tag */
            tag?: (string|null);

            /** AllianceBrief notice */
            notice?: (string|null);

            /** AllianceBrief leader_id */
            leader_id?: (number|Long|null);

            /** AllianceBrief leader_name */
            leader_name?: (string|null);

            /** AllianceBrief member_count */
            member_count?: (number|null);

            /** AllianceBrief max_members */
            max_members?: (number|null);

            /** AllianceBrief power */
            power?: (number|Long|null);
        }

        /** Represents an AllianceBrief. */
        class AllianceBrief implements IAllianceBrief {

            /**
             * Constructs a new AllianceBrief.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceBrief);

            /** AllianceBrief alliance_id. */
            public alliance_id: (number|Long);

            /** AllianceBrief sector_id. */
            public sector_id: number;

            /** AllianceBrief name. */
            public name: string;

            /** AllianceBrief tag. */
            public tag: string;

            /** AllianceBrief notice. */
            public notice: string;

            /** AllianceBrief leader_id. */
            public leader_id: (number|Long);

            /** AllianceBrief leader_name. */
            public leader_name: string;

            /** AllianceBrief member_count. */
            public member_count: number;

            /** AllianceBrief max_members. */
            public max_members: number;

            /** AllianceBrief power. */
            public power: (number|Long);

            /**
             * Creates a new AllianceBrief instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceBrief instance
             */
            public static create(properties?: simplegoactor.client.IAllianceBrief): simplegoactor.client.AllianceBrief;

            /**
             * Encodes the specified AllianceBrief message. Does not implicitly {@link simplegoactor.client.AllianceBrief.verify|verify} messages.
             * @param message AllianceBrief message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceBrief, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceBrief message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceBrief.verify|verify} messages.
             * @param message AllianceBrief message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceBrief, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceBrief message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceBrief
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceBrief;

            /**
             * Decodes an AllianceBrief message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceBrief
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceBrief;

            /**
             * Verifies an AllianceBrief message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceBrief message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceBrief
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceBrief;

            /**
             * Creates a plain object from an AllianceBrief message. Also converts values to other types if specified.
             * @param message AllianceBrief
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceBrief, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceBrief to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceBrief
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceMemberInfo. */
        interface IAllianceMemberInfo {

            /** AllianceMemberInfo player_id */
            player_id?: (number|Long|null);

            /** AllianceMemberInfo nickname */
            nickname?: (string|null);

            /** AllianceMemberInfo rank */
            rank?: (number|null);

            /** AllianceMemberInfo official_type */
            official_type?: (number|null);

            /** AllianceMemberInfo power */
            power?: (number|Long|null);

            /** AllianceMemberInfo donate_points */
            donate_points?: (number|Long|null);

            /** AllianceMemberInfo current_server_id */
            current_server_id?: (number|null);

            /** AllianceMemberInfo online */
            online?: (boolean|null);
        }

        /** Represents an AllianceMemberInfo. */
        class AllianceMemberInfo implements IAllianceMemberInfo {

            /**
             * Constructs a new AllianceMemberInfo.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceMemberInfo);

            /** AllianceMemberInfo player_id. */
            public player_id: (number|Long);

            /** AllianceMemberInfo nickname. */
            public nickname: string;

            /** AllianceMemberInfo rank. */
            public rank: number;

            /** AllianceMemberInfo official_type. */
            public official_type: number;

            /** AllianceMemberInfo power. */
            public power: (number|Long);

            /** AllianceMemberInfo donate_points. */
            public donate_points: (number|Long);

            /** AllianceMemberInfo current_server_id. */
            public current_server_id: number;

            /** AllianceMemberInfo online. */
            public online: boolean;

            /**
             * Creates a new AllianceMemberInfo instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceMemberInfo instance
             */
            public static create(properties?: simplegoactor.client.IAllianceMemberInfo): simplegoactor.client.AllianceMemberInfo;

            /**
             * Encodes the specified AllianceMemberInfo message. Does not implicitly {@link simplegoactor.client.AllianceMemberInfo.verify|verify} messages.
             * @param message AllianceMemberInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceMemberInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceMemberInfo message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceMemberInfo.verify|verify} messages.
             * @param message AllianceMemberInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceMemberInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceMemberInfo message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceMemberInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceMemberInfo;

            /**
             * Decodes an AllianceMemberInfo message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceMemberInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceMemberInfo;

            /**
             * Verifies an AllianceMemberInfo message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceMemberInfo message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceMemberInfo
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceMemberInfo;

            /**
             * Creates a plain object from an AllianceMemberInfo message. Also converts values to other types if specified.
             * @param message AllianceMemberInfo
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceMemberInfo, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceMemberInfo to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceMemberInfo
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceApplyInfo. */
        interface IAllianceApplyInfo {

            /** AllianceApplyInfo player_id */
            player_id?: (number|Long|null);

            /** AllianceApplyInfo nickname */
            nickname?: (string|null);

            /** AllianceApplyInfo power */
            power?: (number|Long|null);

            /** AllianceApplyInfo message */
            message?: (string|null);

            /** AllianceApplyInfo applied_at */
            applied_at?: (number|Long|null);
        }

        /** Represents an AllianceApplyInfo. */
        class AllianceApplyInfo implements IAllianceApplyInfo {

            /**
             * Constructs a new AllianceApplyInfo.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceApplyInfo);

            /** AllianceApplyInfo player_id. */
            public player_id: (number|Long);

            /** AllianceApplyInfo nickname. */
            public nickname: string;

            /** AllianceApplyInfo power. */
            public power: (number|Long);

            /** AllianceApplyInfo message. */
            public message: string;

            /** AllianceApplyInfo applied_at. */
            public applied_at: (number|Long);

            /**
             * Creates a new AllianceApplyInfo instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceApplyInfo instance
             */
            public static create(properties?: simplegoactor.client.IAllianceApplyInfo): simplegoactor.client.AllianceApplyInfo;

            /**
             * Encodes the specified AllianceApplyInfo message. Does not implicitly {@link simplegoactor.client.AllianceApplyInfo.verify|verify} messages.
             * @param message AllianceApplyInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceApplyInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceApplyInfo message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceApplyInfo.verify|verify} messages.
             * @param message AllianceApplyInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceApplyInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceApplyInfo message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceApplyInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceApplyInfo;

            /**
             * Decodes an AllianceApplyInfo message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceApplyInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceApplyInfo;

            /**
             * Verifies an AllianceApplyInfo message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceApplyInfo message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceApplyInfo
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceApplyInfo;

            /**
             * Creates a plain object from an AllianceApplyInfo message. Also converts values to other types if specified.
             * @param message AllianceApplyInfo
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceApplyInfo, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceApplyInfo to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceApplyInfo
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceHelpItem. */
        interface IAllianceHelpItem {

            /** AllianceHelpItem help_id */
            help_id?: (string|null);

            /** AllianceHelpItem player_id */
            player_id?: (number|Long|null);

            /** AllianceHelpItem nickname */
            nickname?: (string|null);

            /** AllianceHelpItem queue_id */
            queue_id?: (string|null);

            /** AllianceHelpItem queue_type */
            queue_type?: (number|null);

            /** AllianceHelpItem help_count */
            help_count?: (number|null);

            /** AllianceHelpItem max_help_count */
            max_help_count?: (number|null);
        }

        /** Represents an AllianceHelpItem. */
        class AllianceHelpItem implements IAllianceHelpItem {

            /**
             * Constructs a new AllianceHelpItem.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceHelpItem);

            /** AllianceHelpItem help_id. */
            public help_id: string;

            /** AllianceHelpItem player_id. */
            public player_id: (number|Long);

            /** AllianceHelpItem nickname. */
            public nickname: string;

            /** AllianceHelpItem queue_id. */
            public queue_id: string;

            /** AllianceHelpItem queue_type. */
            public queue_type: number;

            /** AllianceHelpItem help_count. */
            public help_count: number;

            /** AllianceHelpItem max_help_count. */
            public max_help_count: number;

            /**
             * Creates a new AllianceHelpItem instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceHelpItem instance
             */
            public static create(properties?: simplegoactor.client.IAllianceHelpItem): simplegoactor.client.AllianceHelpItem;

            /**
             * Encodes the specified AllianceHelpItem message. Does not implicitly {@link simplegoactor.client.AllianceHelpItem.verify|verify} messages.
             * @param message AllianceHelpItem message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceHelpItem, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceHelpItem message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceHelpItem.verify|verify} messages.
             * @param message AllianceHelpItem message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceHelpItem, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceHelpItem message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceHelpItem
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceHelpItem;

            /**
             * Decodes an AllianceHelpItem message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceHelpItem
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceHelpItem;

            /**
             * Verifies an AllianceHelpItem message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceHelpItem message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceHelpItem
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceHelpItem;

            /**
             * Creates a plain object from an AllianceHelpItem message. Also converts values to other types if specified.
             * @param message AllianceHelpItem
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceHelpItem, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceHelpItem to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceHelpItem
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceLogItem. */
        interface IAllianceLogItem {

            /** AllianceLogItem created_at */
            created_at?: (number|Long|null);

            /** AllianceLogItem content */
            content?: (string|null);
        }

        /** Represents an AllianceLogItem. */
        class AllianceLogItem implements IAllianceLogItem {

            /**
             * Constructs a new AllianceLogItem.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceLogItem);

            /** AllianceLogItem created_at. */
            public created_at: (number|Long);

            /** AllianceLogItem content. */
            public content: string;

            /**
             * Creates a new AllianceLogItem instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceLogItem instance
             */
            public static create(properties?: simplegoactor.client.IAllianceLogItem): simplegoactor.client.AllianceLogItem;

            /**
             * Encodes the specified AllianceLogItem message. Does not implicitly {@link simplegoactor.client.AllianceLogItem.verify|verify} messages.
             * @param message AllianceLogItem message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceLogItem, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceLogItem message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceLogItem.verify|verify} messages.
             * @param message AllianceLogItem message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceLogItem, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceLogItem message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceLogItem
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceLogItem;

            /**
             * Decodes an AllianceLogItem message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceLogItem
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceLogItem;

            /**
             * Verifies an AllianceLogItem message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceLogItem message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceLogItem
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceLogItem;

            /**
             * Creates a plain object from an AllianceLogItem message. Also converts values to other types if specified.
             * @param message AllianceLogItem
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceLogItem, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceLogItem to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceLogItem
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllianceDetail. */
        interface IAllianceDetail {

            /** AllianceDetail brief */
            brief?: (simplegoactor.client.IAllianceBrief|null);

            /** AllianceDetail level */
            level?: (number|null);

            /** AllianceDetail territory_count */
            territory_count?: (number|null);

            /** AllianceDetail territory_limit */
            territory_limit?: (number|null);

            /** AllianceDetail tech_levels */
            tech_levels?: ({ [k: string]: number }|null);

            /** AllianceDetail tech_exp */
            tech_exp?: ({ [k: string]: (number|Long) }|null);

            /** AllianceDetail members */
            members?: (simplegoactor.client.IAllianceMemberInfo[]|null);

            /** AllianceDetail applies */
            applies?: (simplegoactor.client.IAllianceApplyInfo[]|null);

            /** AllianceDetail logs */
            logs?: (simplegoactor.client.IAllianceLogItem[]|null);
        }

        /** Represents an AllianceDetail. */
        class AllianceDetail implements IAllianceDetail {

            /**
             * Constructs a new AllianceDetail.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllianceDetail);

            /** AllianceDetail brief. */
            public brief?: (simplegoactor.client.IAllianceBrief|null);

            /** AllianceDetail level. */
            public level: number;

            /** AllianceDetail territory_count. */
            public territory_count: number;

            /** AllianceDetail territory_limit. */
            public territory_limit: number;

            /** AllianceDetail tech_levels. */
            public tech_levels: { [k: string]: number };

            /** AllianceDetail tech_exp. */
            public tech_exp: { [k: string]: (number|Long) };

            /** AllianceDetail members. */
            public members: simplegoactor.client.IAllianceMemberInfo[];

            /** AllianceDetail applies. */
            public applies: simplegoactor.client.IAllianceApplyInfo[];

            /** AllianceDetail logs. */
            public logs: simplegoactor.client.IAllianceLogItem[];

            /**
             * Creates a new AllianceDetail instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllianceDetail instance
             */
            public static create(properties?: simplegoactor.client.IAllianceDetail): simplegoactor.client.AllianceDetail;

            /**
             * Encodes the specified AllianceDetail message. Does not implicitly {@link simplegoactor.client.AllianceDetail.verify|verify} messages.
             * @param message AllianceDetail message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllianceDetail, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllianceDetail message, length delimited. Does not implicitly {@link simplegoactor.client.AllianceDetail.verify|verify} messages.
             * @param message AllianceDetail message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllianceDetail, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllianceDetail message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllianceDetail
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllianceDetail;

            /**
             * Decodes an AllianceDetail message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllianceDetail
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllianceDetail;

            /**
             * Verifies an AllianceDetail message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllianceDetail message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllianceDetail
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllianceDetail;

            /**
             * Creates a plain object from an AllianceDetail message. Also converts values to other types if specified.
             * @param message AllianceDetail
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllianceDetail, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllianceDetail to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllianceDetail
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MailListReq. */
        interface IMailListReq {

            /** MailListReq category */
            category?: (number|null);
        }

        /** Represents a MailListReq. */
        class MailListReq implements IMailListReq {

            /**
             * Constructs a new MailListReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMailListReq);

            /** MailListReq category. */
            public category: number;

            /**
             * Creates a new MailListReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MailListReq instance
             */
            public static create(properties?: simplegoactor.client.IMailListReq): simplegoactor.client.MailListReq;

            /**
             * Encodes the specified MailListReq message. Does not implicitly {@link simplegoactor.client.MailListReq.verify|verify} messages.
             * @param message MailListReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMailListReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MailListReq message, length delimited. Does not implicitly {@link simplegoactor.client.MailListReq.verify|verify} messages.
             * @param message MailListReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMailListReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MailListReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MailListReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MailListReq;

            /**
             * Decodes a MailListReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MailListReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MailListReq;

            /**
             * Verifies a MailListReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MailListReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MailListReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MailListReq;

            /**
             * Creates a plain object from a MailListReq message. Also converts values to other types if specified.
             * @param message MailListReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MailListReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MailListReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MailListReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MailListResp. */
        interface IMailListResp {

            /** MailListResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** MailListResp mails */
            mails?: (simplegoactor.client.IMailItem[]|null);

            /** MailListResp unread_count */
            unread_count?: (number|null);
        }

        /** Represents a MailListResp. */
        class MailListResp implements IMailListResp {

            /**
             * Constructs a new MailListResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMailListResp);

            /** MailListResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** MailListResp mails. */
            public mails: simplegoactor.client.IMailItem[];

            /** MailListResp unread_count. */
            public unread_count: number;

            /**
             * Creates a new MailListResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MailListResp instance
             */
            public static create(properties?: simplegoactor.client.IMailListResp): simplegoactor.client.MailListResp;

            /**
             * Encodes the specified MailListResp message. Does not implicitly {@link simplegoactor.client.MailListResp.verify|verify} messages.
             * @param message MailListResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMailListResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MailListResp message, length delimited. Does not implicitly {@link simplegoactor.client.MailListResp.verify|verify} messages.
             * @param message MailListResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMailListResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MailListResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MailListResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MailListResp;

            /**
             * Decodes a MailListResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MailListResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MailListResp;

            /**
             * Verifies a MailListResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MailListResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MailListResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MailListResp;

            /**
             * Creates a plain object from a MailListResp message. Also converts values to other types if specified.
             * @param message MailListResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MailListResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MailListResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MailListResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MailReadReq. */
        interface IMailReadReq {

            /** MailReadReq mail_id */
            mail_id?: (number|Long|null);
        }

        /** Represents a MailReadReq. */
        class MailReadReq implements IMailReadReq {

            /**
             * Constructs a new MailReadReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMailReadReq);

            /** MailReadReq mail_id. */
            public mail_id: (number|Long);

            /**
             * Creates a new MailReadReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MailReadReq instance
             */
            public static create(properties?: simplegoactor.client.IMailReadReq): simplegoactor.client.MailReadReq;

            /**
             * Encodes the specified MailReadReq message. Does not implicitly {@link simplegoactor.client.MailReadReq.verify|verify} messages.
             * @param message MailReadReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMailReadReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MailReadReq message, length delimited. Does not implicitly {@link simplegoactor.client.MailReadReq.verify|verify} messages.
             * @param message MailReadReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMailReadReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MailReadReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MailReadReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MailReadReq;

            /**
             * Decodes a MailReadReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MailReadReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MailReadReq;

            /**
             * Verifies a MailReadReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MailReadReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MailReadReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MailReadReq;

            /**
             * Creates a plain object from a MailReadReq message. Also converts values to other types if specified.
             * @param message MailReadReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MailReadReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MailReadReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MailReadReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MailReadResp. */
        interface IMailReadResp {

            /** MailReadResp code */
            code?: (simplegoactor.client.ErrorCode|null);
        }

        /** Represents a MailReadResp. */
        class MailReadResp implements IMailReadResp {

            /**
             * Constructs a new MailReadResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMailReadResp);

            /** MailReadResp code. */
            public code: simplegoactor.client.ErrorCode;

            /**
             * Creates a new MailReadResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MailReadResp instance
             */
            public static create(properties?: simplegoactor.client.IMailReadResp): simplegoactor.client.MailReadResp;

            /**
             * Encodes the specified MailReadResp message. Does not implicitly {@link simplegoactor.client.MailReadResp.verify|verify} messages.
             * @param message MailReadResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMailReadResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MailReadResp message, length delimited. Does not implicitly {@link simplegoactor.client.MailReadResp.verify|verify} messages.
             * @param message MailReadResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMailReadResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MailReadResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MailReadResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MailReadResp;

            /**
             * Decodes a MailReadResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MailReadResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MailReadResp;

            /**
             * Verifies a MailReadResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MailReadResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MailReadResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MailReadResp;

            /**
             * Creates a plain object from a MailReadResp message. Also converts values to other types if specified.
             * @param message MailReadResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MailReadResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MailReadResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MailReadResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MailClaimReq. */
        interface IMailClaimReq {

            /** MailClaimReq mail_id */
            mail_id?: (number|Long|null);
        }

        /** Represents a MailClaimReq. */
        class MailClaimReq implements IMailClaimReq {

            /**
             * Constructs a new MailClaimReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMailClaimReq);

            /** MailClaimReq mail_id. */
            public mail_id: (number|Long);

            /**
             * Creates a new MailClaimReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MailClaimReq instance
             */
            public static create(properties?: simplegoactor.client.IMailClaimReq): simplegoactor.client.MailClaimReq;

            /**
             * Encodes the specified MailClaimReq message. Does not implicitly {@link simplegoactor.client.MailClaimReq.verify|verify} messages.
             * @param message MailClaimReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMailClaimReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MailClaimReq message, length delimited. Does not implicitly {@link simplegoactor.client.MailClaimReq.verify|verify} messages.
             * @param message MailClaimReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMailClaimReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MailClaimReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MailClaimReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MailClaimReq;

            /**
             * Decodes a MailClaimReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MailClaimReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MailClaimReq;

            /**
             * Verifies a MailClaimReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MailClaimReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MailClaimReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MailClaimReq;

            /**
             * Creates a plain object from a MailClaimReq message. Also converts values to other types if specified.
             * @param message MailClaimReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MailClaimReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MailClaimReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MailClaimReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MailClaimResp. */
        interface IMailClaimResp {

            /** MailClaimResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** MailClaimResp claimed_items */
            claimed_items?: (simplegoactor.client.IItemStack[]|null);
        }

        /** Represents a MailClaimResp. */
        class MailClaimResp implements IMailClaimResp {

            /**
             * Constructs a new MailClaimResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMailClaimResp);

            /** MailClaimResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** MailClaimResp claimed_items. */
            public claimed_items: simplegoactor.client.IItemStack[];

            /**
             * Creates a new MailClaimResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MailClaimResp instance
             */
            public static create(properties?: simplegoactor.client.IMailClaimResp): simplegoactor.client.MailClaimResp;

            /**
             * Encodes the specified MailClaimResp message. Does not implicitly {@link simplegoactor.client.MailClaimResp.verify|verify} messages.
             * @param message MailClaimResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMailClaimResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MailClaimResp message, length delimited. Does not implicitly {@link simplegoactor.client.MailClaimResp.verify|verify} messages.
             * @param message MailClaimResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMailClaimResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MailClaimResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MailClaimResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MailClaimResp;

            /**
             * Decodes a MailClaimResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MailClaimResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MailClaimResp;

            /**
             * Verifies a MailClaimResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MailClaimResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MailClaimResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MailClaimResp;

            /**
             * Creates a plain object from a MailClaimResp message. Also converts values to other types if specified.
             * @param message MailClaimResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MailClaimResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MailClaimResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MailClaimResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MailDeleteReq. */
        interface IMailDeleteReq {

            /** MailDeleteReq mail_id */
            mail_id?: (number|Long|null);
        }

        /** Represents a MailDeleteReq. */
        class MailDeleteReq implements IMailDeleteReq {

            /**
             * Constructs a new MailDeleteReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMailDeleteReq);

            /** MailDeleteReq mail_id. */
            public mail_id: (number|Long);

            /**
             * Creates a new MailDeleteReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MailDeleteReq instance
             */
            public static create(properties?: simplegoactor.client.IMailDeleteReq): simplegoactor.client.MailDeleteReq;

            /**
             * Encodes the specified MailDeleteReq message. Does not implicitly {@link simplegoactor.client.MailDeleteReq.verify|verify} messages.
             * @param message MailDeleteReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMailDeleteReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MailDeleteReq message, length delimited. Does not implicitly {@link simplegoactor.client.MailDeleteReq.verify|verify} messages.
             * @param message MailDeleteReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMailDeleteReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MailDeleteReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MailDeleteReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MailDeleteReq;

            /**
             * Decodes a MailDeleteReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MailDeleteReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MailDeleteReq;

            /**
             * Verifies a MailDeleteReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MailDeleteReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MailDeleteReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MailDeleteReq;

            /**
             * Creates a plain object from a MailDeleteReq message. Also converts values to other types if specified.
             * @param message MailDeleteReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MailDeleteReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MailDeleteReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MailDeleteReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MailDeleteResp. */
        interface IMailDeleteResp {

            /** MailDeleteResp code */
            code?: (simplegoactor.client.ErrorCode|null);
        }

        /** Represents a MailDeleteResp. */
        class MailDeleteResp implements IMailDeleteResp {

            /**
             * Constructs a new MailDeleteResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMailDeleteResp);

            /** MailDeleteResp code. */
            public code: simplegoactor.client.ErrorCode;

            /**
             * Creates a new MailDeleteResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MailDeleteResp instance
             */
            public static create(properties?: simplegoactor.client.IMailDeleteResp): simplegoactor.client.MailDeleteResp;

            /**
             * Encodes the specified MailDeleteResp message. Does not implicitly {@link simplegoactor.client.MailDeleteResp.verify|verify} messages.
             * @param message MailDeleteResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMailDeleteResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MailDeleteResp message, length delimited. Does not implicitly {@link simplegoactor.client.MailDeleteResp.verify|verify} messages.
             * @param message MailDeleteResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMailDeleteResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MailDeleteResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MailDeleteResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MailDeleteResp;

            /**
             * Decodes a MailDeleteResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MailDeleteResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MailDeleteResp;

            /**
             * Verifies a MailDeleteResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MailDeleteResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MailDeleteResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MailDeleteResp;

            /**
             * Creates a plain object from a MailDeleteResp message. Also converts values to other types if specified.
             * @param message MailDeleteResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MailDeleteResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MailDeleteResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MailDeleteResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MailNewPush. */
        interface IMailNewPush {

            /** MailNewPush mail */
            mail?: (simplegoactor.client.IMailItem|null);

            /** MailNewPush unread_count */
            unread_count?: (number|null);
        }

        /** Represents a MailNewPush. */
        class MailNewPush implements IMailNewPush {

            /**
             * Constructs a new MailNewPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMailNewPush);

            /** MailNewPush mail. */
            public mail?: (simplegoactor.client.IMailItem|null);

            /** MailNewPush unread_count. */
            public unread_count: number;

            /**
             * Creates a new MailNewPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MailNewPush instance
             */
            public static create(properties?: simplegoactor.client.IMailNewPush): simplegoactor.client.MailNewPush;

            /**
             * Encodes the specified MailNewPush message. Does not implicitly {@link simplegoactor.client.MailNewPush.verify|verify} messages.
             * @param message MailNewPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMailNewPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MailNewPush message, length delimited. Does not implicitly {@link simplegoactor.client.MailNewPush.verify|verify} messages.
             * @param message MailNewPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMailNewPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MailNewPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MailNewPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MailNewPush;

            /**
             * Decodes a MailNewPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MailNewPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MailNewPush;

            /**
             * Verifies a MailNewPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MailNewPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MailNewPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MailNewPush;

            /**
             * Creates a plain object from a MailNewPush message. Also converts values to other types if specified.
             * @param message MailNewPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MailNewPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MailNewPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MailNewPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** MailCategory enum. */
        enum MailCategory {
            MAIL_CATEGORY_ALL = 0,
            MAIL_CATEGORY_SYSTEM = 1,
            MAIL_CATEGORY_BATTLE = 2,
            MAIL_CATEGORY_SCOUT = 3,
            MAIL_CATEGORY_GATHER = 4
        }

        /** Properties of a MailItem. */
        interface IMailItem {

            /** MailItem mail_id */
            mail_id?: (number|Long|null);

            /** MailItem category */
            category?: (simplegoactor.client.MailCategory|null);

            /** MailItem title */
            title?: (string|null);

            /** MailItem content */
            content?: (string|null);

            /** MailItem report_json */
            report_json?: (string|null);

            /** MailItem attachments */
            attachments?: (simplegoactor.client.IItemStack[]|null);

            /** MailItem read */
            read?: (boolean|null);

            /** MailItem claimed */
            claimed?: (boolean|null);

            /** MailItem created_at */
            created_at?: (number|Long|null);

            /** MailItem expire_at */
            expire_at?: (number|Long|null);
        }

        /** Represents a MailItem. */
        class MailItem implements IMailItem {

            /**
             * Constructs a new MailItem.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMailItem);

            /** MailItem mail_id. */
            public mail_id: (number|Long);

            /** MailItem category. */
            public category: simplegoactor.client.MailCategory;

            /** MailItem title. */
            public title: string;

            /** MailItem content. */
            public content: string;

            /** MailItem report_json. */
            public report_json: string;

            /** MailItem attachments. */
            public attachments: simplegoactor.client.IItemStack[];

            /** MailItem read. */
            public read: boolean;

            /** MailItem claimed. */
            public claimed: boolean;

            /** MailItem created_at. */
            public created_at: (number|Long);

            /** MailItem expire_at. */
            public expire_at: (number|Long);

            /**
             * Creates a new MailItem instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MailItem instance
             */
            public static create(properties?: simplegoactor.client.IMailItem): simplegoactor.client.MailItem;

            /**
             * Encodes the specified MailItem message. Does not implicitly {@link simplegoactor.client.MailItem.verify|verify} messages.
             * @param message MailItem message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMailItem, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MailItem message, length delimited. Does not implicitly {@link simplegoactor.client.MailItem.verify|verify} messages.
             * @param message MailItem message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMailItem, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MailItem message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MailItem
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MailItem;

            /**
             * Decodes a MailItem message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MailItem
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MailItem;

            /**
             * Verifies a MailItem message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MailItem message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MailItem
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MailItem;

            /**
             * Creates a plain object from a MailItem message. Also converts values to other types if specified.
             * @param message MailItem
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MailItem, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MailItem to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MailItem
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a RankListReq. */
        interface IRankListReq {

            /** RankListReq rank_type */
            rank_type?: (simplegoactor.client.RankType|null);

            /** RankListReq top_n */
            top_n?: (number|null);
        }

        /** Represents a RankListReq. */
        class RankListReq implements IRankListReq {

            /**
             * Constructs a new RankListReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IRankListReq);

            /** RankListReq rank_type. */
            public rank_type: simplegoactor.client.RankType;

            /** RankListReq top_n. */
            public top_n: number;

            /**
             * Creates a new RankListReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns RankListReq instance
             */
            public static create(properties?: simplegoactor.client.IRankListReq): simplegoactor.client.RankListReq;

            /**
             * Encodes the specified RankListReq message. Does not implicitly {@link simplegoactor.client.RankListReq.verify|verify} messages.
             * @param message RankListReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IRankListReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified RankListReq message, length delimited. Does not implicitly {@link simplegoactor.client.RankListReq.verify|verify} messages.
             * @param message RankListReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IRankListReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a RankListReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns RankListReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.RankListReq;

            /**
             * Decodes a RankListReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns RankListReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.RankListReq;

            /**
             * Verifies a RankListReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a RankListReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns RankListReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.RankListReq;

            /**
             * Creates a plain object from a RankListReq message. Also converts values to other types if specified.
             * @param message RankListReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.RankListReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this RankListReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for RankListReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a RankListResp. */
        interface IRankListResp {

            /** RankListResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** RankListResp rank_type */
            rank_type?: (simplegoactor.client.RankType|null);

            /** RankListResp entries */
            entries?: (simplegoactor.client.IRankEntry[]|null);

            /** RankListResp my_entry */
            my_entry?: (simplegoactor.client.IRankEntry|null);
        }

        /** Represents a RankListResp. */
        class RankListResp implements IRankListResp {

            /**
             * Constructs a new RankListResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IRankListResp);

            /** RankListResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** RankListResp rank_type. */
            public rank_type: simplegoactor.client.RankType;

            /** RankListResp entries. */
            public entries: simplegoactor.client.IRankEntry[];

            /** RankListResp my_entry. */
            public my_entry?: (simplegoactor.client.IRankEntry|null);

            /**
             * Creates a new RankListResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns RankListResp instance
             */
            public static create(properties?: simplegoactor.client.IRankListResp): simplegoactor.client.RankListResp;

            /**
             * Encodes the specified RankListResp message. Does not implicitly {@link simplegoactor.client.RankListResp.verify|verify} messages.
             * @param message RankListResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IRankListResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified RankListResp message, length delimited. Does not implicitly {@link simplegoactor.client.RankListResp.verify|verify} messages.
             * @param message RankListResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IRankListResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a RankListResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns RankListResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.RankListResp;

            /**
             * Decodes a RankListResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns RankListResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.RankListResp;

            /**
             * Verifies a RankListResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a RankListResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns RankListResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.RankListResp;

            /**
             * Creates a plain object from a RankListResp message. Also converts values to other types if specified.
             * @param message RankListResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.RankListResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this RankListResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for RankListResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** RankType enum. */
        enum RankType {
            RANK_TYPE_UNKNOWN = 0,
            RANK_TYPE_SLG_POWER = 1,
            RANK_TYPE_SLG_KILL = 2,
            RANK_TYPE_SLG_ALLIANCE_POWER = 3,
            RANK_TYPE_KVK_PLAYER_SCORE = 4,
            RANK_TYPE_KVK_ALLIANCE_SCORE = 5,
            RANK_TYPE_KVK_SECTOR_SCORE = 6
        }

        /** Properties of a RankEntry. */
        interface IRankEntry {

            /** RankEntry rank */
            rank?: (number|null);

            /** RankEntry entity_id */
            entity_id?: (number|Long|null);

            /** RankEntry name */
            name?: (string|null);

            /** RankEntry tag */
            tag?: (string|null);

            /** RankEntry sector_id */
            sector_id?: (number|null);

            /** RankEntry score */
            score?: (number|Long|null);

            /** RankEntry updated_at */
            updated_at?: (number|Long|null);
        }

        /** Represents a RankEntry. */
        class RankEntry implements IRankEntry {

            /**
             * Constructs a new RankEntry.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IRankEntry);

            /** RankEntry rank. */
            public rank: number;

            /** RankEntry entity_id. */
            public entity_id: (number|Long);

            /** RankEntry name. */
            public name: string;

            /** RankEntry tag. */
            public tag: string;

            /** RankEntry sector_id. */
            public sector_id: number;

            /** RankEntry score. */
            public score: (number|Long);

            /** RankEntry updated_at. */
            public updated_at: (number|Long);

            /**
             * Creates a new RankEntry instance using the specified properties.
             * @param [properties] Properties to set
             * @returns RankEntry instance
             */
            public static create(properties?: simplegoactor.client.IRankEntry): simplegoactor.client.RankEntry;

            /**
             * Encodes the specified RankEntry message. Does not implicitly {@link simplegoactor.client.RankEntry.verify|verify} messages.
             * @param message RankEntry message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IRankEntry, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified RankEntry message, length delimited. Does not implicitly {@link simplegoactor.client.RankEntry.verify|verify} messages.
             * @param message RankEntry message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IRankEntry, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a RankEntry message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns RankEntry
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.RankEntry;

            /**
             * Decodes a RankEntry message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns RankEntry
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.RankEntry;

            /**
             * Verifies a RankEntry message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a RankEntry message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns RankEntry
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.RankEntry;

            /**
             * Creates a plain object from a RankEntry message. Also converts values to other types if specified.
             * @param message RankEntry
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.RankEntry, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this RankEntry to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for RankEntry
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a ChatHistoryReq. */
        interface IChatHistoryReq {

            /** ChatHistoryReq channel */
            channel?: (simplegoactor.client.ChatChannel|null);
        }

        /** Represents a ChatHistoryReq. */
        class ChatHistoryReq implements IChatHistoryReq {

            /**
             * Constructs a new ChatHistoryReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IChatHistoryReq);

            /** ChatHistoryReq channel. */
            public channel: simplegoactor.client.ChatChannel;

            /**
             * Creates a new ChatHistoryReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns ChatHistoryReq instance
             */
            public static create(properties?: simplegoactor.client.IChatHistoryReq): simplegoactor.client.ChatHistoryReq;

            /**
             * Encodes the specified ChatHistoryReq message. Does not implicitly {@link simplegoactor.client.ChatHistoryReq.verify|verify} messages.
             * @param message ChatHistoryReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IChatHistoryReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified ChatHistoryReq message, length delimited. Does not implicitly {@link simplegoactor.client.ChatHistoryReq.verify|verify} messages.
             * @param message ChatHistoryReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IChatHistoryReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a ChatHistoryReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns ChatHistoryReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.ChatHistoryReq;

            /**
             * Decodes a ChatHistoryReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns ChatHistoryReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.ChatHistoryReq;

            /**
             * Verifies a ChatHistoryReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a ChatHistoryReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns ChatHistoryReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.ChatHistoryReq;

            /**
             * Creates a plain object from a ChatHistoryReq message. Also converts values to other types if specified.
             * @param message ChatHistoryReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.ChatHistoryReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this ChatHistoryReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for ChatHistoryReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a ChatHistoryResp. */
        interface IChatHistoryResp {

            /** ChatHistoryResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** ChatHistoryResp channel */
            channel?: (simplegoactor.client.ChatChannel|null);

            /** ChatHistoryResp messages */
            messages?: (simplegoactor.client.IChatMessage[]|null);
        }

        /** Represents a ChatHistoryResp. */
        class ChatHistoryResp implements IChatHistoryResp {

            /**
             * Constructs a new ChatHistoryResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IChatHistoryResp);

            /** ChatHistoryResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** ChatHistoryResp channel. */
            public channel: simplegoactor.client.ChatChannel;

            /** ChatHistoryResp messages. */
            public messages: simplegoactor.client.IChatMessage[];

            /**
             * Creates a new ChatHistoryResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns ChatHistoryResp instance
             */
            public static create(properties?: simplegoactor.client.IChatHistoryResp): simplegoactor.client.ChatHistoryResp;

            /**
             * Encodes the specified ChatHistoryResp message. Does not implicitly {@link simplegoactor.client.ChatHistoryResp.verify|verify} messages.
             * @param message ChatHistoryResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IChatHistoryResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified ChatHistoryResp message, length delimited. Does not implicitly {@link simplegoactor.client.ChatHistoryResp.verify|verify} messages.
             * @param message ChatHistoryResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IChatHistoryResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a ChatHistoryResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns ChatHistoryResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.ChatHistoryResp;

            /**
             * Decodes a ChatHistoryResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns ChatHistoryResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.ChatHistoryResp;

            /**
             * Verifies a ChatHistoryResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a ChatHistoryResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns ChatHistoryResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.ChatHistoryResp;

            /**
             * Creates a plain object from a ChatHistoryResp message. Also converts values to other types if specified.
             * @param message ChatHistoryResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.ChatHistoryResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this ChatHistoryResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for ChatHistoryResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a ChatSendReq. */
        interface IChatSendReq {

            /** ChatSendReq channel */
            channel?: (simplegoactor.client.ChatChannel|null);

            /** ChatSendReq content */
            content?: (string|null);
        }

        /** Represents a ChatSendReq. */
        class ChatSendReq implements IChatSendReq {

            /**
             * Constructs a new ChatSendReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IChatSendReq);

            /** ChatSendReq channel. */
            public channel: simplegoactor.client.ChatChannel;

            /** ChatSendReq content. */
            public content: string;

            /**
             * Creates a new ChatSendReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns ChatSendReq instance
             */
            public static create(properties?: simplegoactor.client.IChatSendReq): simplegoactor.client.ChatSendReq;

            /**
             * Encodes the specified ChatSendReq message. Does not implicitly {@link simplegoactor.client.ChatSendReq.verify|verify} messages.
             * @param message ChatSendReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IChatSendReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified ChatSendReq message, length delimited. Does not implicitly {@link simplegoactor.client.ChatSendReq.verify|verify} messages.
             * @param message ChatSendReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IChatSendReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a ChatSendReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns ChatSendReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.ChatSendReq;

            /**
             * Decodes a ChatSendReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns ChatSendReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.ChatSendReq;

            /**
             * Verifies a ChatSendReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a ChatSendReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns ChatSendReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.ChatSendReq;

            /**
             * Creates a plain object from a ChatSendReq message. Also converts values to other types if specified.
             * @param message ChatSendReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.ChatSendReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this ChatSendReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for ChatSendReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a ChatSendResp. */
        interface IChatSendResp {

            /** ChatSendResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** ChatSendResp message */
            message?: (simplegoactor.client.IChatMessage|null);
        }

        /** Represents a ChatSendResp. */
        class ChatSendResp implements IChatSendResp {

            /**
             * Constructs a new ChatSendResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IChatSendResp);

            /** ChatSendResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** ChatSendResp message. */
            public message?: (simplegoactor.client.IChatMessage|null);

            /**
             * Creates a new ChatSendResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns ChatSendResp instance
             */
            public static create(properties?: simplegoactor.client.IChatSendResp): simplegoactor.client.ChatSendResp;

            /**
             * Encodes the specified ChatSendResp message. Does not implicitly {@link simplegoactor.client.ChatSendResp.verify|verify} messages.
             * @param message ChatSendResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IChatSendResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified ChatSendResp message, length delimited. Does not implicitly {@link simplegoactor.client.ChatSendResp.verify|verify} messages.
             * @param message ChatSendResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IChatSendResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a ChatSendResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns ChatSendResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.ChatSendResp;

            /**
             * Decodes a ChatSendResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns ChatSendResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.ChatSendResp;

            /**
             * Verifies a ChatSendResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a ChatSendResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns ChatSendResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.ChatSendResp;

            /**
             * Creates a plain object from a ChatSendResp message. Also converts values to other types if specified.
             * @param message ChatSendResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.ChatSendResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this ChatSendResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for ChatSendResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a ChatMsgPush. */
        interface IChatMsgPush {

            /** ChatMsgPush message */
            message?: (simplegoactor.client.IChatMessage|null);
        }

        /** Represents a ChatMsgPush. */
        class ChatMsgPush implements IChatMsgPush {

            /**
             * Constructs a new ChatMsgPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IChatMsgPush);

            /** ChatMsgPush message. */
            public message?: (simplegoactor.client.IChatMessage|null);

            /**
             * Creates a new ChatMsgPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns ChatMsgPush instance
             */
            public static create(properties?: simplegoactor.client.IChatMsgPush): simplegoactor.client.ChatMsgPush;

            /**
             * Encodes the specified ChatMsgPush message. Does not implicitly {@link simplegoactor.client.ChatMsgPush.verify|verify} messages.
             * @param message ChatMsgPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IChatMsgPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified ChatMsgPush message, length delimited. Does not implicitly {@link simplegoactor.client.ChatMsgPush.verify|verify} messages.
             * @param message ChatMsgPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IChatMsgPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a ChatMsgPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns ChatMsgPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.ChatMsgPush;

            /**
             * Decodes a ChatMsgPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns ChatMsgPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.ChatMsgPush;

            /**
             * Verifies a ChatMsgPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a ChatMsgPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns ChatMsgPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.ChatMsgPush;

            /**
             * Creates a plain object from a ChatMsgPush message. Also converts values to other types if specified.
             * @param message ChatMsgPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.ChatMsgPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this ChatMsgPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for ChatMsgPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** ChatChannel enum. */
        enum ChatChannel {
            CHAT_CHANNEL_UNKNOWN = 0,
            CHAT_CHANNEL_WORLD = 1,
            CHAT_CHANNEL_ALLIANCE = 2,
            CHAT_CHANNEL_CROSS = 3
        }

        /** Properties of a ChatMessage. */
        interface IChatMessage {

            /** ChatMessage msg_id */
            msg_id?: (string|null);

            /** ChatMessage channel */
            channel?: (simplegoactor.client.ChatChannel|null);

            /** ChatMessage sender_id */
            sender_id?: (number|Long|null);

            /** ChatMessage sender_name */
            sender_name?: (string|null);

            /** ChatMessage sender_sector */
            sender_sector?: (number|null);

            /** ChatMessage alliance_tag */
            alliance_tag?: (string|null);

            /** ChatMessage content */
            content?: (string|null);

            /** ChatMessage sent_at_ms */
            sent_at_ms?: (number|Long|null);
        }

        /** Represents a ChatMessage. */
        class ChatMessage implements IChatMessage {

            /**
             * Constructs a new ChatMessage.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IChatMessage);

            /** ChatMessage msg_id. */
            public msg_id: string;

            /** ChatMessage channel. */
            public channel: simplegoactor.client.ChatChannel;

            /** ChatMessage sender_id. */
            public sender_id: (number|Long);

            /** ChatMessage sender_name. */
            public sender_name: string;

            /** ChatMessage sender_sector. */
            public sender_sector: number;

            /** ChatMessage alliance_tag. */
            public alliance_tag: string;

            /** ChatMessage content. */
            public content: string;

            /** ChatMessage sent_at_ms. */
            public sent_at_ms: (number|Long);

            /**
             * Creates a new ChatMessage instance using the specified properties.
             * @param [properties] Properties to set
             * @returns ChatMessage instance
             */
            public static create(properties?: simplegoactor.client.IChatMessage): simplegoactor.client.ChatMessage;

            /**
             * Encodes the specified ChatMessage message. Does not implicitly {@link simplegoactor.client.ChatMessage.verify|verify} messages.
             * @param message ChatMessage message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IChatMessage, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified ChatMessage message, length delimited. Does not implicitly {@link simplegoactor.client.ChatMessage.verify|verify} messages.
             * @param message ChatMessage message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IChatMessage, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a ChatMessage message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns ChatMessage
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.ChatMessage;

            /**
             * Decodes a ChatMessage message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns ChatMessage
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.ChatMessage;

            /**
             * Verifies a ChatMessage message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a ChatMessage message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns ChatMessage
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.ChatMessage;

            /**
             * Creates a plain object from a ChatMessage message. Also converts values to other types if specified.
             * @param message ChatMessage
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.ChatMessage, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this ChatMessage to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for ChatMessage
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }
    }
}
