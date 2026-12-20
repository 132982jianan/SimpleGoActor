import * as $protobuf from "protobufjs";
import Long = require("long");
/** Namespace simplegoactor. */
export namespace simplegoactor {

    /** Namespace client. */
    namespace client {

        /** MsgId enum. */
        enum MsgId {
            MSG_ID_NONE = 0,
            HEART_REQ = 1001,
            HEART_RESP = 1002,
            ACCOUNT_LOGIN_REQ = 1003,
            ACCOUNT_LOGIN_RESP = 1004,
            SECTOR_LIST_REQ = 1005,
            SECTOR_LIST_RESP = 1006,
            PLAYER_LOGIN_REQ = 1007,
            PLAYER_LOGIN_RESP = 1008,
            DAILY_CLAIM_REQ = 1009,
            DAILY_CLAIM_RESP = 1010,
            ACCOUNT_LOGOUT_PUSH = 1100,
            ACCOUNT_FAIL_PUSH = 1102,
            PLAYER_INFO_PUSH = 1104,
            PLAYER_LOGIN_FINISH_PUSH = 1106,
            GOMOKU_MATCH_START_REQ = 2001,
            GOMOKU_MATCH_START_RESP = 2002,
            GOMOKU_MATCH_CANCEL_REQ = 2003,
            GOMOKU_MATCH_CANCEL_RESP = 2004,
            GOMOKU_MOVE_REQ = 2005,
            GOMOKU_MOVE_RESP = 2006,
            GOMOKU_RESIGN_REQ = 2007,
            GOMOKU_RESIGN_RESP = 2008,
            GOMOKU_DRAW_OFFER_REQ = 2009,
            GOMOKU_DRAW_OFFER_RESP = 2010,
            GOMOKU_DRAW_RESPOND_REQ = 2011,
            GOMOKU_DRAW_RESPOND_RESP = 2012,
            GOMOKU_MATCH_SUCCESS_PUSH = 2100,
            GOMOKU_ROOM_SNAPSHOT_PUSH = 2102,
            GOMOKU_MOVE_PUSH = 2104,
            GOMOKU_DRAW_OFFER_PUSH = 2106,
            GOMOKU_DRAW_RESULT_PUSH = 2108,
            GOMOKU_PLAYER_STATUS_PUSH = 2110,
            GOMOKU_GAME_OVER_PUSH = 2112
        }

        /** ErrorCode enum. */
        enum ErrorCode {
            ERROR_CODE_OK = 0,
            ERROR_CODE_UNKNOWN = 1,
            ERROR_CODE_INVALID_PARAM = 2,
            ERROR_CODE_NOT_LOGGED_IN = 3,
            ERROR_CODE_SERVICE_UNAVAILABLE = 4,
            LOGIN_ALREADY_LOGIN = 101,
            LOGIN_INVALID_ACCOUNT = 102,
            LOGIN_SECTOR_NOT_FOUND = 103,
            LOGIN_PLAYER_ALREADY_ONLINE = 104,
            DAILY_ALREADY_CLAIMED = 201,
            BEANS_NOT_ENOUGH = 202,
            GOMOKU_ALREADY_MATCHING = 301,
            GOMOKU_NOT_MATCHING = 302,
            GOMOKU_ALREADY_IN_ROOM = 303,
            GOMOKU_NOT_IN_ROOM = 304,
            GOMOKU_ROOM_NOT_FOUND = 305,
            GOMOKU_NOT_YOUR_TURN = 306,
            GOMOKU_CELL_OCCUPIED = 307,
            GOMOKU_GAME_ALREADY_OVER = 308,
            GOMOKU_DRAW_ALREADY_PENDING = 309,
            GOMOKU_DRAW_NOT_PENDING = 310,
            GOMOKU_DRAW_CANNOT_RESPOND_SELF = 311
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

        /** LoginType enum. */
        enum LoginType {
            LOGIN_TYPE_NONE = 0,
            LOGIN_TYPE_DEBUG = 1
        }

        /** Properties of a PlayerBrief. */
        interface IPlayerBrief {

            /** PlayerBrief player_id */
            player_id?: (number|Long|null);

            /** PlayerBrief nickname */
            nickname?: (string|null);

            /** PlayerBrief score */
            score?: (number|null);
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

            /** PlayerBrief nickname. */
            public nickname: string;

            /** PlayerBrief score. */
            public score: number;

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

        /** Properties of an AccountLoginReq. */
        interface IAccountLoginReq {

            /** AccountLoginReq login_type */
            login_type?: (simplegoactor.client.LoginType|null);

            /** AccountLoginReq account */
            account?: (string|null);
        }

        /** Represents an AccountLoginReq. */
        class AccountLoginReq implements IAccountLoginReq {

            /**
             * Constructs a new AccountLoginReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAccountLoginReq);

            /** AccountLoginReq login_type. */
            public login_type: simplegoactor.client.LoginType;

            /** AccountLoginReq account. */
            public account: string;

            /**
             * Creates a new AccountLoginReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AccountLoginReq instance
             */
            public static create(properties?: simplegoactor.client.IAccountLoginReq): simplegoactor.client.AccountLoginReq;

            /**
             * Encodes the specified AccountLoginReq message. Does not implicitly {@link simplegoactor.client.AccountLoginReq.verify|verify} messages.
             * @param message AccountLoginReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAccountLoginReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AccountLoginReq message, length delimited. Does not implicitly {@link simplegoactor.client.AccountLoginReq.verify|verify} messages.
             * @param message AccountLoginReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAccountLoginReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AccountLoginReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AccountLoginReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AccountLoginReq;

            /**
             * Decodes an AccountLoginReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AccountLoginReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AccountLoginReq;

            /**
             * Verifies an AccountLoginReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AccountLoginReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AccountLoginReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AccountLoginReq;

            /**
             * Creates a plain object from an AccountLoginReq message. Also converts values to other types if specified.
             * @param message AccountLoginReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AccountLoginReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AccountLoginReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AccountLoginReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AccountLoginResp. */
        interface IAccountLoginResp {

            /** AccountLoginResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** AccountLoginResp account */
            account?: (string|null);
        }

        /** Represents an AccountLoginResp. */
        class AccountLoginResp implements IAccountLoginResp {

            /**
             * Constructs a new AccountLoginResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAccountLoginResp);

            /** AccountLoginResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** AccountLoginResp account. */
            public account: string;

            /**
             * Creates a new AccountLoginResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AccountLoginResp instance
             */
            public static create(properties?: simplegoactor.client.IAccountLoginResp): simplegoactor.client.AccountLoginResp;

            /**
             * Encodes the specified AccountLoginResp message. Does not implicitly {@link simplegoactor.client.AccountLoginResp.verify|verify} messages.
             * @param message AccountLoginResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAccountLoginResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AccountLoginResp message, length delimited. Does not implicitly {@link simplegoactor.client.AccountLoginResp.verify|verify} messages.
             * @param message AccountLoginResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAccountLoginResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AccountLoginResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AccountLoginResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AccountLoginResp;

            /**
             * Decodes an AccountLoginResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AccountLoginResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AccountLoginResp;

            /**
             * Verifies an AccountLoginResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AccountLoginResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AccountLoginResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AccountLoginResp;

            /**
             * Creates a plain object from an AccountLoginResp message. Also converts values to other types if specified.
             * @param message AccountLoginResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AccountLoginResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AccountLoginResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AccountLoginResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SectorListReq. */
        interface ISectorListReq {
        }

        /** Represents a SectorListReq. */
        class SectorListReq implements ISectorListReq {

            /**
             * Constructs a new SectorListReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISectorListReq);

            /**
             * Creates a new SectorListReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SectorListReq instance
             */
            public static create(properties?: simplegoactor.client.ISectorListReq): simplegoactor.client.SectorListReq;

            /**
             * Encodes the specified SectorListReq message. Does not implicitly {@link simplegoactor.client.SectorListReq.verify|verify} messages.
             * @param message SectorListReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISectorListReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SectorListReq message, length delimited. Does not implicitly {@link simplegoactor.client.SectorListReq.verify|verify} messages.
             * @param message SectorListReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISectorListReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SectorListReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SectorListReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SectorListReq;

            /**
             * Decodes a SectorListReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SectorListReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SectorListReq;

            /**
             * Verifies a SectorListReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SectorListReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SectorListReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SectorListReq;

            /**
             * Creates a plain object from a SectorListReq message. Also converts values to other types if specified.
             * @param message SectorListReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SectorListReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SectorListReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SectorListReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SectorListResp. */
        interface ISectorListResp {

            /** SectorListResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SectorListResp sectors */
            sectors?: (simplegoactor.client.ISectorInfo[]|null);
        }

        /** Represents a SectorListResp. */
        class SectorListResp implements ISectorListResp {

            /**
             * Constructs a new SectorListResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISectorListResp);

            /** SectorListResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SectorListResp sectors. */
            public sectors: simplegoactor.client.ISectorInfo[];

            /**
             * Creates a new SectorListResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SectorListResp instance
             */
            public static create(properties?: simplegoactor.client.ISectorListResp): simplegoactor.client.SectorListResp;

            /**
             * Encodes the specified SectorListResp message. Does not implicitly {@link simplegoactor.client.SectorListResp.verify|verify} messages.
             * @param message SectorListResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISectorListResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SectorListResp message, length delimited. Does not implicitly {@link simplegoactor.client.SectorListResp.verify|verify} messages.
             * @param message SectorListResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISectorListResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SectorListResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SectorListResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SectorListResp;

            /**
             * Decodes a SectorListResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SectorListResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SectorListResp;

            /**
             * Verifies a SectorListResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SectorListResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SectorListResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SectorListResp;

            /**
             * Creates a plain object from a SectorListResp message. Also converts values to other types if specified.
             * @param message SectorListResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SectorListResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SectorListResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SectorListResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a PlayerLoginReq. */
        interface IPlayerLoginReq {

            /** PlayerLoginReq sector_id */
            sector_id?: (number|null);
        }

        /** Represents a PlayerLoginReq. */
        class PlayerLoginReq implements IPlayerLoginReq {

            /**
             * Constructs a new PlayerLoginReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IPlayerLoginReq);

            /** PlayerLoginReq sector_id. */
            public sector_id: number;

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

            /** PlayerLoginResp player_id */
            player_id?: (number|Long|null);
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

            /** PlayerLoginResp player_id. */
            public player_id: (number|Long);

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

        /** Properties of a DailyClaimReq. */
        interface IDailyClaimReq {
        }

        /** Represents a DailyClaimReq. */
        class DailyClaimReq implements IDailyClaimReq {

            /**
             * Constructs a new DailyClaimReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IDailyClaimReq);

            /**
             * Creates a new DailyClaimReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns DailyClaimReq instance
             */
            public static create(properties?: simplegoactor.client.IDailyClaimReq): simplegoactor.client.DailyClaimReq;

            /**
             * Encodes the specified DailyClaimReq message. Does not implicitly {@link simplegoactor.client.DailyClaimReq.verify|verify} messages.
             * @param message DailyClaimReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IDailyClaimReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified DailyClaimReq message, length delimited. Does not implicitly {@link simplegoactor.client.DailyClaimReq.verify|verify} messages.
             * @param message DailyClaimReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IDailyClaimReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a DailyClaimReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns DailyClaimReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.DailyClaimReq;

            /**
             * Decodes a DailyClaimReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns DailyClaimReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.DailyClaimReq;

            /**
             * Verifies a DailyClaimReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a DailyClaimReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns DailyClaimReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.DailyClaimReq;

            /**
             * Creates a plain object from a DailyClaimReq message. Also converts values to other types if specified.
             * @param message DailyClaimReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.DailyClaimReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this DailyClaimReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for DailyClaimReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a DailyClaimResp. */
        interface IDailyClaimResp {

            /** DailyClaimResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** DailyClaimResp claim_beans */
            claim_beans?: (number|Long|null);

            /** DailyClaimResp total_beans */
            total_beans?: (number|Long|null);

            /** DailyClaimResp claim_day */
            claim_day?: (string|null);
        }

        /** Represents a DailyClaimResp. */
        class DailyClaimResp implements IDailyClaimResp {

            /**
             * Constructs a new DailyClaimResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IDailyClaimResp);

            /** DailyClaimResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** DailyClaimResp claim_beans. */
            public claim_beans: (number|Long);

            /** DailyClaimResp total_beans. */
            public total_beans: (number|Long);

            /** DailyClaimResp claim_day. */
            public claim_day: string;

            /**
             * Creates a new DailyClaimResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns DailyClaimResp instance
             */
            public static create(properties?: simplegoactor.client.IDailyClaimResp): simplegoactor.client.DailyClaimResp;

            /**
             * Encodes the specified DailyClaimResp message. Does not implicitly {@link simplegoactor.client.DailyClaimResp.verify|verify} messages.
             * @param message DailyClaimResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IDailyClaimResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified DailyClaimResp message, length delimited. Does not implicitly {@link simplegoactor.client.DailyClaimResp.verify|verify} messages.
             * @param message DailyClaimResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IDailyClaimResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a DailyClaimResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns DailyClaimResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.DailyClaimResp;

            /**
             * Decodes a DailyClaimResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns DailyClaimResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.DailyClaimResp;

            /**
             * Verifies a DailyClaimResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a DailyClaimResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns DailyClaimResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.DailyClaimResp;

            /**
             * Creates a plain object from a DailyClaimResp message. Also converts values to other types if specified.
             * @param message DailyClaimResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.DailyClaimResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this DailyClaimResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for DailyClaimResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AccountLogoutPush. */
        interface IAccountLogoutPush {

            /** AccountLogoutPush reason */
            reason?: (simplegoactor.client.LogoutReason|null);

            /** AccountLogoutPush message */
            message?: (string|null);
        }

        /** Represents an AccountLogoutPush. */
        class AccountLogoutPush implements IAccountLogoutPush {

            /**
             * Constructs a new AccountLogoutPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAccountLogoutPush);

            /** AccountLogoutPush reason. */
            public reason: simplegoactor.client.LogoutReason;

            /** AccountLogoutPush message. */
            public message: string;

            /**
             * Creates a new AccountLogoutPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AccountLogoutPush instance
             */
            public static create(properties?: simplegoactor.client.IAccountLogoutPush): simplegoactor.client.AccountLogoutPush;

            /**
             * Encodes the specified AccountLogoutPush message. Does not implicitly {@link simplegoactor.client.AccountLogoutPush.verify|verify} messages.
             * @param message AccountLogoutPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAccountLogoutPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AccountLogoutPush message, length delimited. Does not implicitly {@link simplegoactor.client.AccountLogoutPush.verify|verify} messages.
             * @param message AccountLogoutPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAccountLogoutPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AccountLogoutPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AccountLogoutPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AccountLogoutPush;

            /**
             * Decodes an AccountLogoutPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AccountLogoutPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AccountLogoutPush;

            /**
             * Verifies an AccountLogoutPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AccountLogoutPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AccountLogoutPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AccountLogoutPush;

            /**
             * Creates a plain object from an AccountLogoutPush message. Also converts values to other types if specified.
             * @param message AccountLogoutPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AccountLogoutPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AccountLogoutPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AccountLogoutPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AccountFailPush. */
        interface IAccountFailPush {

            /** AccountFailPush code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** AccountFailPush message */
            message?: (string|null);
        }

        /** Represents an AccountFailPush. */
        class AccountFailPush implements IAccountFailPush {

            /**
             * Constructs a new AccountFailPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAccountFailPush);

            /** AccountFailPush code. */
            public code: simplegoactor.client.ErrorCode;

            /** AccountFailPush message. */
            public message: string;

            /**
             * Creates a new AccountFailPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AccountFailPush instance
             */
            public static create(properties?: simplegoactor.client.IAccountFailPush): simplegoactor.client.AccountFailPush;

            /**
             * Encodes the specified AccountFailPush message. Does not implicitly {@link simplegoactor.client.AccountFailPush.verify|verify} messages.
             * @param message AccountFailPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAccountFailPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AccountFailPush message, length delimited. Does not implicitly {@link simplegoactor.client.AccountFailPush.verify|verify} messages.
             * @param message AccountFailPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAccountFailPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AccountFailPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AccountFailPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AccountFailPush;

            /**
             * Decodes an AccountFailPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AccountFailPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AccountFailPush;

            /**
             * Verifies an AccountFailPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AccountFailPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AccountFailPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AccountFailPush;

            /**
             * Creates a plain object from an AccountFailPush message. Also converts values to other types if specified.
             * @param message AccountFailPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AccountFailPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AccountFailPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AccountFailPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a PlayerInfoPush. */
        interface IPlayerInfoPush {

            /** PlayerInfoPush player_id */
            player_id?: (number|Long|null);

            /** PlayerInfoPush account */
            account?: (string|null);

            /** PlayerInfoPush nickname */
            nickname?: (string|null);

            /** PlayerInfoPush beans */
            beans?: (number|Long|null);

            /** PlayerInfoPush score */
            score?: (number|null);

            /** PlayerInfoPush win_count */
            win_count?: (number|null);

            /** PlayerInfoPush lose_count */
            lose_count?: (number|null);

            /** PlayerInfoPush draw_count */
            draw_count?: (number|null);

            /** PlayerInfoPush last_claim_day */
            last_claim_day?: (string|null);

            /** PlayerInfoPush can_claim_today */
            can_claim_today?: (boolean|null);

            /** PlayerInfoPush matching */
            matching?: (boolean|null);

            /** PlayerInfoPush room_id */
            room_id?: (number|Long|null);
        }

        /** Represents a PlayerInfoPush. */
        class PlayerInfoPush implements IPlayerInfoPush {

            /**
             * Constructs a new PlayerInfoPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IPlayerInfoPush);

            /** PlayerInfoPush player_id. */
            public player_id: (number|Long);

            /** PlayerInfoPush account. */
            public account: string;

            /** PlayerInfoPush nickname. */
            public nickname: string;

            /** PlayerInfoPush beans. */
            public beans: (number|Long);

            /** PlayerInfoPush score. */
            public score: number;

            /** PlayerInfoPush win_count. */
            public win_count: number;

            /** PlayerInfoPush lose_count. */
            public lose_count: number;

            /** PlayerInfoPush draw_count. */
            public draw_count: number;

            /** PlayerInfoPush last_claim_day. */
            public last_claim_day: string;

            /** PlayerInfoPush can_claim_today. */
            public can_claim_today: boolean;

            /** PlayerInfoPush matching. */
            public matching: boolean;

            /** PlayerInfoPush room_id. */
            public room_id: (number|Long);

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

        /** Properties of a PlayerLoginFinishPush. */
        interface IPlayerLoginFinishPush {

            /** PlayerLoginFinishPush player_id */
            player_id?: (number|Long|null);

            /** PlayerLoginFinishPush has_active_room */
            has_active_room?: (boolean|null);

            /** PlayerLoginFinishPush active_room_id */
            active_room_id?: (number|Long|null);
        }

        /** Represents a PlayerLoginFinishPush. */
        class PlayerLoginFinishPush implements IPlayerLoginFinishPush {

            /**
             * Constructs a new PlayerLoginFinishPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IPlayerLoginFinishPush);

            /** PlayerLoginFinishPush player_id. */
            public player_id: (number|Long);

            /** PlayerLoginFinishPush has_active_room. */
            public has_active_room: boolean;

            /** PlayerLoginFinishPush active_room_id. */
            public active_room_id: (number|Long);

            /**
             * Creates a new PlayerLoginFinishPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns PlayerLoginFinishPush instance
             */
            public static create(properties?: simplegoactor.client.IPlayerLoginFinishPush): simplegoactor.client.PlayerLoginFinishPush;

            /**
             * Encodes the specified PlayerLoginFinishPush message. Does not implicitly {@link simplegoactor.client.PlayerLoginFinishPush.verify|verify} messages.
             * @param message PlayerLoginFinishPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IPlayerLoginFinishPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified PlayerLoginFinishPush message, length delimited. Does not implicitly {@link simplegoactor.client.PlayerLoginFinishPush.verify|verify} messages.
             * @param message PlayerLoginFinishPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IPlayerLoginFinishPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a PlayerLoginFinishPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns PlayerLoginFinishPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.PlayerLoginFinishPush;

            /**
             * Decodes a PlayerLoginFinishPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns PlayerLoginFinishPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.PlayerLoginFinishPush;

            /**
             * Verifies a PlayerLoginFinishPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a PlayerLoginFinishPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns PlayerLoginFinishPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.PlayerLoginFinishPush;

            /**
             * Creates a plain object from a PlayerLoginFinishPush message. Also converts values to other types if specified.
             * @param message PlayerLoginFinishPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.PlayerLoginFinishPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this PlayerLoginFinishPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for PlayerLoginFinishPush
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
            LOGOUT_HEARTBEAT_TIMEOUT = 3
        }

        /** Properties of a GomokuMatchStartReq. */
        interface IGomokuMatchStartReq {
        }

        /** Represents a GomokuMatchStartReq. */
        class GomokuMatchStartReq implements IGomokuMatchStartReq {

            /**
             * Constructs a new GomokuMatchStartReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGomokuMatchStartReq);

            /**
             * Creates a new GomokuMatchStartReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GomokuMatchStartReq instance
             */
            public static create(properties?: simplegoactor.client.IGomokuMatchStartReq): simplegoactor.client.GomokuMatchStartReq;

            /**
             * Encodes the specified GomokuMatchStartReq message. Does not implicitly {@link simplegoactor.client.GomokuMatchStartReq.verify|verify} messages.
             * @param message GomokuMatchStartReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGomokuMatchStartReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GomokuMatchStartReq message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuMatchStartReq.verify|verify} messages.
             * @param message GomokuMatchStartReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGomokuMatchStartReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GomokuMatchStartReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GomokuMatchStartReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GomokuMatchStartReq;

            /**
             * Decodes a GomokuMatchStartReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GomokuMatchStartReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GomokuMatchStartReq;

            /**
             * Verifies a GomokuMatchStartReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GomokuMatchStartReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GomokuMatchStartReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GomokuMatchStartReq;

            /**
             * Creates a plain object from a GomokuMatchStartReq message. Also converts values to other types if specified.
             * @param message GomokuMatchStartReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GomokuMatchStartReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GomokuMatchStartReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GomokuMatchStartReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a GomokuMatchStartResp. */
        interface IGomokuMatchStartResp {

            /** GomokuMatchStartResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** GomokuMatchStartResp entry_fee */
            entry_fee?: (number|Long|null);

            /** GomokuMatchStartResp beans */
            beans?: (number|Long|null);
        }

        /** Represents a GomokuMatchStartResp. */
        class GomokuMatchStartResp implements IGomokuMatchStartResp {

            /**
             * Constructs a new GomokuMatchStartResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGomokuMatchStartResp);

            /** GomokuMatchStartResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** GomokuMatchStartResp entry_fee. */
            public entry_fee: (number|Long);

            /** GomokuMatchStartResp beans. */
            public beans: (number|Long);

            /**
             * Creates a new GomokuMatchStartResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GomokuMatchStartResp instance
             */
            public static create(properties?: simplegoactor.client.IGomokuMatchStartResp): simplegoactor.client.GomokuMatchStartResp;

            /**
             * Encodes the specified GomokuMatchStartResp message. Does not implicitly {@link simplegoactor.client.GomokuMatchStartResp.verify|verify} messages.
             * @param message GomokuMatchStartResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGomokuMatchStartResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GomokuMatchStartResp message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuMatchStartResp.verify|verify} messages.
             * @param message GomokuMatchStartResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGomokuMatchStartResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GomokuMatchStartResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GomokuMatchStartResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GomokuMatchStartResp;

            /**
             * Decodes a GomokuMatchStartResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GomokuMatchStartResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GomokuMatchStartResp;

            /**
             * Verifies a GomokuMatchStartResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GomokuMatchStartResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GomokuMatchStartResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GomokuMatchStartResp;

            /**
             * Creates a plain object from a GomokuMatchStartResp message. Also converts values to other types if specified.
             * @param message GomokuMatchStartResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GomokuMatchStartResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GomokuMatchStartResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GomokuMatchStartResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a GomokuMatchCancelReq. */
        interface IGomokuMatchCancelReq {
        }

        /** Represents a GomokuMatchCancelReq. */
        class GomokuMatchCancelReq implements IGomokuMatchCancelReq {

            /**
             * Constructs a new GomokuMatchCancelReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGomokuMatchCancelReq);

            /**
             * Creates a new GomokuMatchCancelReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GomokuMatchCancelReq instance
             */
            public static create(properties?: simplegoactor.client.IGomokuMatchCancelReq): simplegoactor.client.GomokuMatchCancelReq;

            /**
             * Encodes the specified GomokuMatchCancelReq message. Does not implicitly {@link simplegoactor.client.GomokuMatchCancelReq.verify|verify} messages.
             * @param message GomokuMatchCancelReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGomokuMatchCancelReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GomokuMatchCancelReq message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuMatchCancelReq.verify|verify} messages.
             * @param message GomokuMatchCancelReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGomokuMatchCancelReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GomokuMatchCancelReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GomokuMatchCancelReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GomokuMatchCancelReq;

            /**
             * Decodes a GomokuMatchCancelReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GomokuMatchCancelReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GomokuMatchCancelReq;

            /**
             * Verifies a GomokuMatchCancelReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GomokuMatchCancelReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GomokuMatchCancelReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GomokuMatchCancelReq;

            /**
             * Creates a plain object from a GomokuMatchCancelReq message. Also converts values to other types if specified.
             * @param message GomokuMatchCancelReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GomokuMatchCancelReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GomokuMatchCancelReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GomokuMatchCancelReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a GomokuMatchCancelResp. */
        interface IGomokuMatchCancelResp {

            /** GomokuMatchCancelResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** GomokuMatchCancelResp refunded */
            refunded?: (boolean|null);

            /** GomokuMatchCancelResp refund_beans */
            refund_beans?: (number|Long|null);

            /** GomokuMatchCancelResp beans */
            beans?: (number|Long|null);
        }

        /** Represents a GomokuMatchCancelResp. */
        class GomokuMatchCancelResp implements IGomokuMatchCancelResp {

            /**
             * Constructs a new GomokuMatchCancelResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGomokuMatchCancelResp);

            /** GomokuMatchCancelResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** GomokuMatchCancelResp refunded. */
            public refunded: boolean;

            /** GomokuMatchCancelResp refund_beans. */
            public refund_beans: (number|Long);

            /** GomokuMatchCancelResp beans. */
            public beans: (number|Long);

            /**
             * Creates a new GomokuMatchCancelResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GomokuMatchCancelResp instance
             */
            public static create(properties?: simplegoactor.client.IGomokuMatchCancelResp): simplegoactor.client.GomokuMatchCancelResp;

            /**
             * Encodes the specified GomokuMatchCancelResp message. Does not implicitly {@link simplegoactor.client.GomokuMatchCancelResp.verify|verify} messages.
             * @param message GomokuMatchCancelResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGomokuMatchCancelResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GomokuMatchCancelResp message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuMatchCancelResp.verify|verify} messages.
             * @param message GomokuMatchCancelResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGomokuMatchCancelResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GomokuMatchCancelResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GomokuMatchCancelResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GomokuMatchCancelResp;

            /**
             * Decodes a GomokuMatchCancelResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GomokuMatchCancelResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GomokuMatchCancelResp;

            /**
             * Verifies a GomokuMatchCancelResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GomokuMatchCancelResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GomokuMatchCancelResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GomokuMatchCancelResp;

            /**
             * Creates a plain object from a GomokuMatchCancelResp message. Also converts values to other types if specified.
             * @param message GomokuMatchCancelResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GomokuMatchCancelResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GomokuMatchCancelResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GomokuMatchCancelResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a GomokuMoveReq. */
        interface IGomokuMoveReq {

            /** GomokuMoveReq room_id */
            room_id?: (number|Long|null);

            /** GomokuMoveReq row */
            row?: (number|null);

            /** GomokuMoveReq col */
            col?: (number|null);
        }

        /** Represents a GomokuMoveReq. */
        class GomokuMoveReq implements IGomokuMoveReq {

            /**
             * Constructs a new GomokuMoveReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGomokuMoveReq);

            /** GomokuMoveReq room_id. */
            public room_id: (number|Long);

            /** GomokuMoveReq row. */
            public row: number;

            /** GomokuMoveReq col. */
            public col: number;

            /**
             * Creates a new GomokuMoveReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GomokuMoveReq instance
             */
            public static create(properties?: simplegoactor.client.IGomokuMoveReq): simplegoactor.client.GomokuMoveReq;

            /**
             * Encodes the specified GomokuMoveReq message. Does not implicitly {@link simplegoactor.client.GomokuMoveReq.verify|verify} messages.
             * @param message GomokuMoveReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGomokuMoveReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GomokuMoveReq message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuMoveReq.verify|verify} messages.
             * @param message GomokuMoveReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGomokuMoveReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GomokuMoveReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GomokuMoveReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GomokuMoveReq;

            /**
             * Decodes a GomokuMoveReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GomokuMoveReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GomokuMoveReq;

            /**
             * Verifies a GomokuMoveReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GomokuMoveReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GomokuMoveReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GomokuMoveReq;

            /**
             * Creates a plain object from a GomokuMoveReq message. Also converts values to other types if specified.
             * @param message GomokuMoveReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GomokuMoveReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GomokuMoveReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GomokuMoveReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a GomokuMoveResp. */
        interface IGomokuMoveResp {

            /** GomokuMoveResp code */
            code?: (simplegoactor.client.ErrorCode|null);
        }

        /** Represents a GomokuMoveResp. */
        class GomokuMoveResp implements IGomokuMoveResp {

            /**
             * Constructs a new GomokuMoveResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGomokuMoveResp);

            /** GomokuMoveResp code. */
            public code: simplegoactor.client.ErrorCode;

            /**
             * Creates a new GomokuMoveResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GomokuMoveResp instance
             */
            public static create(properties?: simplegoactor.client.IGomokuMoveResp): simplegoactor.client.GomokuMoveResp;

            /**
             * Encodes the specified GomokuMoveResp message. Does not implicitly {@link simplegoactor.client.GomokuMoveResp.verify|verify} messages.
             * @param message GomokuMoveResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGomokuMoveResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GomokuMoveResp message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuMoveResp.verify|verify} messages.
             * @param message GomokuMoveResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGomokuMoveResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GomokuMoveResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GomokuMoveResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GomokuMoveResp;

            /**
             * Decodes a GomokuMoveResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GomokuMoveResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GomokuMoveResp;

            /**
             * Verifies a GomokuMoveResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GomokuMoveResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GomokuMoveResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GomokuMoveResp;

            /**
             * Creates a plain object from a GomokuMoveResp message. Also converts values to other types if specified.
             * @param message GomokuMoveResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GomokuMoveResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GomokuMoveResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GomokuMoveResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a GomokuResignReq. */
        interface IGomokuResignReq {

            /** GomokuResignReq room_id */
            room_id?: (number|Long|null);
        }

        /** Represents a GomokuResignReq. */
        class GomokuResignReq implements IGomokuResignReq {

            /**
             * Constructs a new GomokuResignReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGomokuResignReq);

            /** GomokuResignReq room_id. */
            public room_id: (number|Long);

            /**
             * Creates a new GomokuResignReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GomokuResignReq instance
             */
            public static create(properties?: simplegoactor.client.IGomokuResignReq): simplegoactor.client.GomokuResignReq;

            /**
             * Encodes the specified GomokuResignReq message. Does not implicitly {@link simplegoactor.client.GomokuResignReq.verify|verify} messages.
             * @param message GomokuResignReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGomokuResignReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GomokuResignReq message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuResignReq.verify|verify} messages.
             * @param message GomokuResignReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGomokuResignReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GomokuResignReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GomokuResignReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GomokuResignReq;

            /**
             * Decodes a GomokuResignReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GomokuResignReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GomokuResignReq;

            /**
             * Verifies a GomokuResignReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GomokuResignReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GomokuResignReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GomokuResignReq;

            /**
             * Creates a plain object from a GomokuResignReq message. Also converts values to other types if specified.
             * @param message GomokuResignReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GomokuResignReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GomokuResignReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GomokuResignReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a GomokuResignResp. */
        interface IGomokuResignResp {

            /** GomokuResignResp code */
            code?: (simplegoactor.client.ErrorCode|null);
        }

        /** Represents a GomokuResignResp. */
        class GomokuResignResp implements IGomokuResignResp {

            /**
             * Constructs a new GomokuResignResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGomokuResignResp);

            /** GomokuResignResp code. */
            public code: simplegoactor.client.ErrorCode;

            /**
             * Creates a new GomokuResignResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GomokuResignResp instance
             */
            public static create(properties?: simplegoactor.client.IGomokuResignResp): simplegoactor.client.GomokuResignResp;

            /**
             * Encodes the specified GomokuResignResp message. Does not implicitly {@link simplegoactor.client.GomokuResignResp.verify|verify} messages.
             * @param message GomokuResignResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGomokuResignResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GomokuResignResp message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuResignResp.verify|verify} messages.
             * @param message GomokuResignResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGomokuResignResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GomokuResignResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GomokuResignResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GomokuResignResp;

            /**
             * Decodes a GomokuResignResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GomokuResignResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GomokuResignResp;

            /**
             * Verifies a GomokuResignResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GomokuResignResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GomokuResignResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GomokuResignResp;

            /**
             * Creates a plain object from a GomokuResignResp message. Also converts values to other types if specified.
             * @param message GomokuResignResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GomokuResignResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GomokuResignResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GomokuResignResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a GomokuDrawOfferReq. */
        interface IGomokuDrawOfferReq {

            /** GomokuDrawOfferReq room_id */
            room_id?: (number|Long|null);
        }

        /** Represents a GomokuDrawOfferReq. */
        class GomokuDrawOfferReq implements IGomokuDrawOfferReq {

            /**
             * Constructs a new GomokuDrawOfferReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGomokuDrawOfferReq);

            /** GomokuDrawOfferReq room_id. */
            public room_id: (number|Long);

            /**
             * Creates a new GomokuDrawOfferReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GomokuDrawOfferReq instance
             */
            public static create(properties?: simplegoactor.client.IGomokuDrawOfferReq): simplegoactor.client.GomokuDrawOfferReq;

            /**
             * Encodes the specified GomokuDrawOfferReq message. Does not implicitly {@link simplegoactor.client.GomokuDrawOfferReq.verify|verify} messages.
             * @param message GomokuDrawOfferReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGomokuDrawOfferReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GomokuDrawOfferReq message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuDrawOfferReq.verify|verify} messages.
             * @param message GomokuDrawOfferReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGomokuDrawOfferReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GomokuDrawOfferReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GomokuDrawOfferReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GomokuDrawOfferReq;

            /**
             * Decodes a GomokuDrawOfferReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GomokuDrawOfferReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GomokuDrawOfferReq;

            /**
             * Verifies a GomokuDrawOfferReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GomokuDrawOfferReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GomokuDrawOfferReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GomokuDrawOfferReq;

            /**
             * Creates a plain object from a GomokuDrawOfferReq message. Also converts values to other types if specified.
             * @param message GomokuDrawOfferReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GomokuDrawOfferReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GomokuDrawOfferReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GomokuDrawOfferReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a GomokuDrawOfferResp. */
        interface IGomokuDrawOfferResp {

            /** GomokuDrawOfferResp code */
            code?: (simplegoactor.client.ErrorCode|null);
        }

        /** Represents a GomokuDrawOfferResp. */
        class GomokuDrawOfferResp implements IGomokuDrawOfferResp {

            /**
             * Constructs a new GomokuDrawOfferResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGomokuDrawOfferResp);

            /** GomokuDrawOfferResp code. */
            public code: simplegoactor.client.ErrorCode;

            /**
             * Creates a new GomokuDrawOfferResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GomokuDrawOfferResp instance
             */
            public static create(properties?: simplegoactor.client.IGomokuDrawOfferResp): simplegoactor.client.GomokuDrawOfferResp;

            /**
             * Encodes the specified GomokuDrawOfferResp message. Does not implicitly {@link simplegoactor.client.GomokuDrawOfferResp.verify|verify} messages.
             * @param message GomokuDrawOfferResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGomokuDrawOfferResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GomokuDrawOfferResp message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuDrawOfferResp.verify|verify} messages.
             * @param message GomokuDrawOfferResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGomokuDrawOfferResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GomokuDrawOfferResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GomokuDrawOfferResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GomokuDrawOfferResp;

            /**
             * Decodes a GomokuDrawOfferResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GomokuDrawOfferResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GomokuDrawOfferResp;

            /**
             * Verifies a GomokuDrawOfferResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GomokuDrawOfferResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GomokuDrawOfferResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GomokuDrawOfferResp;

            /**
             * Creates a plain object from a GomokuDrawOfferResp message. Also converts values to other types if specified.
             * @param message GomokuDrawOfferResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GomokuDrawOfferResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GomokuDrawOfferResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GomokuDrawOfferResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a GomokuDrawRespondReq. */
        interface IGomokuDrawRespondReq {

            /** GomokuDrawRespondReq room_id */
            room_id?: (number|Long|null);

            /** GomokuDrawRespondReq accept */
            accept?: (boolean|null);
        }

        /** Represents a GomokuDrawRespondReq. */
        class GomokuDrawRespondReq implements IGomokuDrawRespondReq {

            /**
             * Constructs a new GomokuDrawRespondReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGomokuDrawRespondReq);

            /** GomokuDrawRespondReq room_id. */
            public room_id: (number|Long);

            /** GomokuDrawRespondReq accept. */
            public accept: boolean;

            /**
             * Creates a new GomokuDrawRespondReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GomokuDrawRespondReq instance
             */
            public static create(properties?: simplegoactor.client.IGomokuDrawRespondReq): simplegoactor.client.GomokuDrawRespondReq;

            /**
             * Encodes the specified GomokuDrawRespondReq message. Does not implicitly {@link simplegoactor.client.GomokuDrawRespondReq.verify|verify} messages.
             * @param message GomokuDrawRespondReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGomokuDrawRespondReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GomokuDrawRespondReq message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuDrawRespondReq.verify|verify} messages.
             * @param message GomokuDrawRespondReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGomokuDrawRespondReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GomokuDrawRespondReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GomokuDrawRespondReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GomokuDrawRespondReq;

            /**
             * Decodes a GomokuDrawRespondReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GomokuDrawRespondReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GomokuDrawRespondReq;

            /**
             * Verifies a GomokuDrawRespondReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GomokuDrawRespondReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GomokuDrawRespondReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GomokuDrawRespondReq;

            /**
             * Creates a plain object from a GomokuDrawRespondReq message. Also converts values to other types if specified.
             * @param message GomokuDrawRespondReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GomokuDrawRespondReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GomokuDrawRespondReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GomokuDrawRespondReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a GomokuDrawRespondResp. */
        interface IGomokuDrawRespondResp {

            /** GomokuDrawRespondResp code */
            code?: (simplegoactor.client.ErrorCode|null);
        }

        /** Represents a GomokuDrawRespondResp. */
        class GomokuDrawRespondResp implements IGomokuDrawRespondResp {

            /**
             * Constructs a new GomokuDrawRespondResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGomokuDrawRespondResp);

            /** GomokuDrawRespondResp code. */
            public code: simplegoactor.client.ErrorCode;

            /**
             * Creates a new GomokuDrawRespondResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GomokuDrawRespondResp instance
             */
            public static create(properties?: simplegoactor.client.IGomokuDrawRespondResp): simplegoactor.client.GomokuDrawRespondResp;

            /**
             * Encodes the specified GomokuDrawRespondResp message. Does not implicitly {@link simplegoactor.client.GomokuDrawRespondResp.verify|verify} messages.
             * @param message GomokuDrawRespondResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGomokuDrawRespondResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GomokuDrawRespondResp message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuDrawRespondResp.verify|verify} messages.
             * @param message GomokuDrawRespondResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGomokuDrawRespondResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GomokuDrawRespondResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GomokuDrawRespondResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GomokuDrawRespondResp;

            /**
             * Decodes a GomokuDrawRespondResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GomokuDrawRespondResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GomokuDrawRespondResp;

            /**
             * Verifies a GomokuDrawRespondResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GomokuDrawRespondResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GomokuDrawRespondResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GomokuDrawRespondResp;

            /**
             * Creates a plain object from a GomokuDrawRespondResp message. Also converts values to other types if specified.
             * @param message GomokuDrawRespondResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GomokuDrawRespondResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GomokuDrawRespondResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GomokuDrawRespondResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a GomokuMatchSuccessPush. */
        interface IGomokuMatchSuccessPush {

            /** GomokuMatchSuccessPush room_id */
            room_id?: (number|Long|null);

            /** GomokuMatchSuccessPush my_color */
            my_color?: (simplegoactor.client.GomokuColor|null);
        }

        /** Represents a GomokuMatchSuccessPush. */
        class GomokuMatchSuccessPush implements IGomokuMatchSuccessPush {

            /**
             * Constructs a new GomokuMatchSuccessPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGomokuMatchSuccessPush);

            /** GomokuMatchSuccessPush room_id. */
            public room_id: (number|Long);

            /** GomokuMatchSuccessPush my_color. */
            public my_color: simplegoactor.client.GomokuColor;

            /**
             * Creates a new GomokuMatchSuccessPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GomokuMatchSuccessPush instance
             */
            public static create(properties?: simplegoactor.client.IGomokuMatchSuccessPush): simplegoactor.client.GomokuMatchSuccessPush;

            /**
             * Encodes the specified GomokuMatchSuccessPush message. Does not implicitly {@link simplegoactor.client.GomokuMatchSuccessPush.verify|verify} messages.
             * @param message GomokuMatchSuccessPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGomokuMatchSuccessPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GomokuMatchSuccessPush message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuMatchSuccessPush.verify|verify} messages.
             * @param message GomokuMatchSuccessPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGomokuMatchSuccessPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GomokuMatchSuccessPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GomokuMatchSuccessPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GomokuMatchSuccessPush;

            /**
             * Decodes a GomokuMatchSuccessPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GomokuMatchSuccessPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GomokuMatchSuccessPush;

            /**
             * Verifies a GomokuMatchSuccessPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GomokuMatchSuccessPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GomokuMatchSuccessPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GomokuMatchSuccessPush;

            /**
             * Creates a plain object from a GomokuMatchSuccessPush message. Also converts values to other types if specified.
             * @param message GomokuMatchSuccessPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GomokuMatchSuccessPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GomokuMatchSuccessPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GomokuMatchSuccessPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a GomokuRoomSnapshotPush. */
        interface IGomokuRoomSnapshotPush {

            /** GomokuRoomSnapshotPush room_id */
            room_id?: (number|Long|null);

            /** GomokuRoomSnapshotPush board_size */
            board_size?: (number|null);

            /** GomokuRoomSnapshotPush cells */
            cells?: (number[]|null);

            /** GomokuRoomSnapshotPush current_turn */
            current_turn?: (simplegoactor.client.GomokuColor|null);

            /** GomokuRoomSnapshotPush move_count */
            move_count?: (number|null);

            /** GomokuRoomSnapshotPush last_move */
            last_move?: (simplegoactor.client.IGomokuMovePoint|null);

            /** GomokuRoomSnapshotPush black_player */
            black_player?: (simplegoactor.client.IGomokuRoomPlayer|null);

            /** GomokuRoomSnapshotPush white_player */
            white_player?: (simplegoactor.client.IGomokuRoomPlayer|null);

            /** GomokuRoomSnapshotPush pending_draw_from_id */
            pending_draw_from_id?: (number|Long|null);

            /** GomokuRoomSnapshotPush is_reconnect */
            is_reconnect?: (boolean|null);
        }

        /** Represents a GomokuRoomSnapshotPush. */
        class GomokuRoomSnapshotPush implements IGomokuRoomSnapshotPush {

            /**
             * Constructs a new GomokuRoomSnapshotPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGomokuRoomSnapshotPush);

            /** GomokuRoomSnapshotPush room_id. */
            public room_id: (number|Long);

            /** GomokuRoomSnapshotPush board_size. */
            public board_size: number;

            /** GomokuRoomSnapshotPush cells. */
            public cells: number[];

            /** GomokuRoomSnapshotPush current_turn. */
            public current_turn: simplegoactor.client.GomokuColor;

            /** GomokuRoomSnapshotPush move_count. */
            public move_count: number;

            /** GomokuRoomSnapshotPush last_move. */
            public last_move?: (simplegoactor.client.IGomokuMovePoint|null);

            /** GomokuRoomSnapshotPush black_player. */
            public black_player?: (simplegoactor.client.IGomokuRoomPlayer|null);

            /** GomokuRoomSnapshotPush white_player. */
            public white_player?: (simplegoactor.client.IGomokuRoomPlayer|null);

            /** GomokuRoomSnapshotPush pending_draw_from_id. */
            public pending_draw_from_id: (number|Long);

            /** GomokuRoomSnapshotPush is_reconnect. */
            public is_reconnect: boolean;

            /**
             * Creates a new GomokuRoomSnapshotPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GomokuRoomSnapshotPush instance
             */
            public static create(properties?: simplegoactor.client.IGomokuRoomSnapshotPush): simplegoactor.client.GomokuRoomSnapshotPush;

            /**
             * Encodes the specified GomokuRoomSnapshotPush message. Does not implicitly {@link simplegoactor.client.GomokuRoomSnapshotPush.verify|verify} messages.
             * @param message GomokuRoomSnapshotPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGomokuRoomSnapshotPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GomokuRoomSnapshotPush message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuRoomSnapshotPush.verify|verify} messages.
             * @param message GomokuRoomSnapshotPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGomokuRoomSnapshotPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GomokuRoomSnapshotPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GomokuRoomSnapshotPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GomokuRoomSnapshotPush;

            /**
             * Decodes a GomokuRoomSnapshotPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GomokuRoomSnapshotPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GomokuRoomSnapshotPush;

            /**
             * Verifies a GomokuRoomSnapshotPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GomokuRoomSnapshotPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GomokuRoomSnapshotPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GomokuRoomSnapshotPush;

            /**
             * Creates a plain object from a GomokuRoomSnapshotPush message. Also converts values to other types if specified.
             * @param message GomokuRoomSnapshotPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GomokuRoomSnapshotPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GomokuRoomSnapshotPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GomokuRoomSnapshotPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a GomokuMovePush. */
        interface IGomokuMovePush {

            /** GomokuMovePush room_id */
            room_id?: (number|Long|null);

            /** GomokuMovePush player_id */
            player_id?: (number|Long|null);

            /** GomokuMovePush color */
            color?: (simplegoactor.client.GomokuColor|null);

            /** GomokuMovePush row */
            row?: (number|null);

            /** GomokuMovePush col */
            col?: (number|null);

            /** GomokuMovePush move_count */
            move_count?: (number|null);

            /** GomokuMovePush next_turn */
            next_turn?: (simplegoactor.client.GomokuColor|null);
        }

        /** Represents a GomokuMovePush. */
        class GomokuMovePush implements IGomokuMovePush {

            /**
             * Constructs a new GomokuMovePush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGomokuMovePush);

            /** GomokuMovePush room_id. */
            public room_id: (number|Long);

            /** GomokuMovePush player_id. */
            public player_id: (number|Long);

            /** GomokuMovePush color. */
            public color: simplegoactor.client.GomokuColor;

            /** GomokuMovePush row. */
            public row: number;

            /** GomokuMovePush col. */
            public col: number;

            /** GomokuMovePush move_count. */
            public move_count: number;

            /** GomokuMovePush next_turn. */
            public next_turn: simplegoactor.client.GomokuColor;

            /**
             * Creates a new GomokuMovePush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GomokuMovePush instance
             */
            public static create(properties?: simplegoactor.client.IGomokuMovePush): simplegoactor.client.GomokuMovePush;

            /**
             * Encodes the specified GomokuMovePush message. Does not implicitly {@link simplegoactor.client.GomokuMovePush.verify|verify} messages.
             * @param message GomokuMovePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGomokuMovePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GomokuMovePush message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuMovePush.verify|verify} messages.
             * @param message GomokuMovePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGomokuMovePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GomokuMovePush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GomokuMovePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GomokuMovePush;

            /**
             * Decodes a GomokuMovePush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GomokuMovePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GomokuMovePush;

            /**
             * Verifies a GomokuMovePush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GomokuMovePush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GomokuMovePush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GomokuMovePush;

            /**
             * Creates a plain object from a GomokuMovePush message. Also converts values to other types if specified.
             * @param message GomokuMovePush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GomokuMovePush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GomokuMovePush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GomokuMovePush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a GomokuDrawOfferPush. */
        interface IGomokuDrawOfferPush {

            /** GomokuDrawOfferPush room_id */
            room_id?: (number|Long|null);

            /** GomokuDrawOfferPush from_player_id */
            from_player_id?: (number|Long|null);
        }

        /** Represents a GomokuDrawOfferPush. */
        class GomokuDrawOfferPush implements IGomokuDrawOfferPush {

            /**
             * Constructs a new GomokuDrawOfferPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGomokuDrawOfferPush);

            /** GomokuDrawOfferPush room_id. */
            public room_id: (number|Long);

            /** GomokuDrawOfferPush from_player_id. */
            public from_player_id: (number|Long);

            /**
             * Creates a new GomokuDrawOfferPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GomokuDrawOfferPush instance
             */
            public static create(properties?: simplegoactor.client.IGomokuDrawOfferPush): simplegoactor.client.GomokuDrawOfferPush;

            /**
             * Encodes the specified GomokuDrawOfferPush message. Does not implicitly {@link simplegoactor.client.GomokuDrawOfferPush.verify|verify} messages.
             * @param message GomokuDrawOfferPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGomokuDrawOfferPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GomokuDrawOfferPush message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuDrawOfferPush.verify|verify} messages.
             * @param message GomokuDrawOfferPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGomokuDrawOfferPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GomokuDrawOfferPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GomokuDrawOfferPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GomokuDrawOfferPush;

            /**
             * Decodes a GomokuDrawOfferPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GomokuDrawOfferPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GomokuDrawOfferPush;

            /**
             * Verifies a GomokuDrawOfferPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GomokuDrawOfferPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GomokuDrawOfferPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GomokuDrawOfferPush;

            /**
             * Creates a plain object from a GomokuDrawOfferPush message. Also converts values to other types if specified.
             * @param message GomokuDrawOfferPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GomokuDrawOfferPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GomokuDrawOfferPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GomokuDrawOfferPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a GomokuDrawResultPush. */
        interface IGomokuDrawResultPush {

            /** GomokuDrawResultPush room_id */
            room_id?: (number|Long|null);

            /** GomokuDrawResultPush from_player_id */
            from_player_id?: (number|Long|null);

            /** GomokuDrawResultPush resp_player_id */
            resp_player_id?: (number|Long|null);

            /** GomokuDrawResultPush accepted */
            accepted?: (boolean|null);
        }

        /** Represents a GomokuDrawResultPush. */
        class GomokuDrawResultPush implements IGomokuDrawResultPush {

            /**
             * Constructs a new GomokuDrawResultPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGomokuDrawResultPush);

            /** GomokuDrawResultPush room_id. */
            public room_id: (number|Long);

            /** GomokuDrawResultPush from_player_id. */
            public from_player_id: (number|Long);

            /** GomokuDrawResultPush resp_player_id. */
            public resp_player_id: (number|Long);

            /** GomokuDrawResultPush accepted. */
            public accepted: boolean;

            /**
             * Creates a new GomokuDrawResultPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GomokuDrawResultPush instance
             */
            public static create(properties?: simplegoactor.client.IGomokuDrawResultPush): simplegoactor.client.GomokuDrawResultPush;

            /**
             * Encodes the specified GomokuDrawResultPush message. Does not implicitly {@link simplegoactor.client.GomokuDrawResultPush.verify|verify} messages.
             * @param message GomokuDrawResultPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGomokuDrawResultPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GomokuDrawResultPush message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuDrawResultPush.verify|verify} messages.
             * @param message GomokuDrawResultPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGomokuDrawResultPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GomokuDrawResultPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GomokuDrawResultPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GomokuDrawResultPush;

            /**
             * Decodes a GomokuDrawResultPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GomokuDrawResultPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GomokuDrawResultPush;

            /**
             * Verifies a GomokuDrawResultPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GomokuDrawResultPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GomokuDrawResultPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GomokuDrawResultPush;

            /**
             * Creates a plain object from a GomokuDrawResultPush message. Also converts values to other types if specified.
             * @param message GomokuDrawResultPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GomokuDrawResultPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GomokuDrawResultPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GomokuDrawResultPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a GomokuPlayerStatusPush. */
        interface IGomokuPlayerStatusPush {

            /** GomokuPlayerStatusPush room_id */
            room_id?: (number|Long|null);

            /** GomokuPlayerStatusPush player_id */
            player_id?: (number|Long|null);

            /** GomokuPlayerStatusPush online */
            online?: (boolean|null);
        }

        /** Represents a GomokuPlayerStatusPush. */
        class GomokuPlayerStatusPush implements IGomokuPlayerStatusPush {

            /**
             * Constructs a new GomokuPlayerStatusPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGomokuPlayerStatusPush);

            /** GomokuPlayerStatusPush room_id. */
            public room_id: (number|Long);

            /** GomokuPlayerStatusPush player_id. */
            public player_id: (number|Long);

            /** GomokuPlayerStatusPush online. */
            public online: boolean;

            /**
             * Creates a new GomokuPlayerStatusPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GomokuPlayerStatusPush instance
             */
            public static create(properties?: simplegoactor.client.IGomokuPlayerStatusPush): simplegoactor.client.GomokuPlayerStatusPush;

            /**
             * Encodes the specified GomokuPlayerStatusPush message. Does not implicitly {@link simplegoactor.client.GomokuPlayerStatusPush.verify|verify} messages.
             * @param message GomokuPlayerStatusPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGomokuPlayerStatusPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GomokuPlayerStatusPush message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuPlayerStatusPush.verify|verify} messages.
             * @param message GomokuPlayerStatusPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGomokuPlayerStatusPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GomokuPlayerStatusPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GomokuPlayerStatusPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GomokuPlayerStatusPush;

            /**
             * Decodes a GomokuPlayerStatusPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GomokuPlayerStatusPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GomokuPlayerStatusPush;

            /**
             * Verifies a GomokuPlayerStatusPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GomokuPlayerStatusPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GomokuPlayerStatusPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GomokuPlayerStatusPush;

            /**
             * Creates a plain object from a GomokuPlayerStatusPush message. Also converts values to other types if specified.
             * @param message GomokuPlayerStatusPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GomokuPlayerStatusPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GomokuPlayerStatusPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GomokuPlayerStatusPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a GomokuGameOverPush. */
        interface IGomokuGameOverPush {

            /** GomokuGameOverPush room_id */
            room_id?: (number|Long|null);

            /** GomokuGameOverPush reason */
            reason?: (simplegoactor.client.GomokuEndReason|null);

            /** GomokuGameOverPush winner_color */
            winner_color?: (simplegoactor.client.GomokuColor|null);

            /** GomokuGameOverPush winner_player_id */
            winner_player_id?: (number|Long|null);

            /** GomokuGameOverPush winning_line */
            winning_line?: (simplegoactor.client.IGomokuMovePoint[]|null);

            /** GomokuGameOverPush my_score_delta */
            my_score_delta?: (number|null);

            /** GomokuGameOverPush my_new_score */
            my_new_score?: (number|null);

            /** GomokuGameOverPush my_beans */
            my_beans?: (number|Long|null);
        }

        /** Represents a GomokuGameOverPush. */
        class GomokuGameOverPush implements IGomokuGameOverPush {

            /**
             * Constructs a new GomokuGameOverPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGomokuGameOverPush);

            /** GomokuGameOverPush room_id. */
            public room_id: (number|Long);

            /** GomokuGameOverPush reason. */
            public reason: simplegoactor.client.GomokuEndReason;

            /** GomokuGameOverPush winner_color. */
            public winner_color: simplegoactor.client.GomokuColor;

            /** GomokuGameOverPush winner_player_id. */
            public winner_player_id: (number|Long);

            /** GomokuGameOverPush winning_line. */
            public winning_line: simplegoactor.client.IGomokuMovePoint[];

            /** GomokuGameOverPush my_score_delta. */
            public my_score_delta: number;

            /** GomokuGameOverPush my_new_score. */
            public my_new_score: number;

            /** GomokuGameOverPush my_beans. */
            public my_beans: (number|Long);

            /**
             * Creates a new GomokuGameOverPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GomokuGameOverPush instance
             */
            public static create(properties?: simplegoactor.client.IGomokuGameOverPush): simplegoactor.client.GomokuGameOverPush;

            /**
             * Encodes the specified GomokuGameOverPush message. Does not implicitly {@link simplegoactor.client.GomokuGameOverPush.verify|verify} messages.
             * @param message GomokuGameOverPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGomokuGameOverPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GomokuGameOverPush message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuGameOverPush.verify|verify} messages.
             * @param message GomokuGameOverPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGomokuGameOverPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GomokuGameOverPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GomokuGameOverPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GomokuGameOverPush;

            /**
             * Decodes a GomokuGameOverPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GomokuGameOverPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GomokuGameOverPush;

            /**
             * Verifies a GomokuGameOverPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GomokuGameOverPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GomokuGameOverPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GomokuGameOverPush;

            /**
             * Creates a plain object from a GomokuGameOverPush message. Also converts values to other types if specified.
             * @param message GomokuGameOverPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GomokuGameOverPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GomokuGameOverPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GomokuGameOverPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** GomokuColor enum. */
        enum GomokuColor {
            GOMOKU_COLOR_NONE = 0,
            GOMOKU_COLOR_BLACK = 1,
            GOMOKU_COLOR_WHITE = 2
        }

        /** GomokuEndReason enum. */
        enum GomokuEndReason {
            GOMOKU_END_NONE = 0,
            GOMOKU_END_FIVE_IN_ROW = 1,
            GOMOKU_END_RESIGN = 2,
            GOMOKU_END_DRAW_AGREED = 3,
            GOMOKU_END_BOARD_FULL = 4
        }

        /** Properties of a GomokuMovePoint. */
        interface IGomokuMovePoint {

            /** GomokuMovePoint row */
            row?: (number|null);

            /** GomokuMovePoint col */
            col?: (number|null);

            /** GomokuMovePoint color */
            color?: (simplegoactor.client.GomokuColor|null);
        }

        /** Represents a GomokuMovePoint. */
        class GomokuMovePoint implements IGomokuMovePoint {

            /**
             * Constructs a new GomokuMovePoint.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGomokuMovePoint);

            /** GomokuMovePoint row. */
            public row: number;

            /** GomokuMovePoint col. */
            public col: number;

            /** GomokuMovePoint color. */
            public color: simplegoactor.client.GomokuColor;

            /**
             * Creates a new GomokuMovePoint instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GomokuMovePoint instance
             */
            public static create(properties?: simplegoactor.client.IGomokuMovePoint): simplegoactor.client.GomokuMovePoint;

            /**
             * Encodes the specified GomokuMovePoint message. Does not implicitly {@link simplegoactor.client.GomokuMovePoint.verify|verify} messages.
             * @param message GomokuMovePoint message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGomokuMovePoint, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GomokuMovePoint message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuMovePoint.verify|verify} messages.
             * @param message GomokuMovePoint message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGomokuMovePoint, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GomokuMovePoint message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GomokuMovePoint
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GomokuMovePoint;

            /**
             * Decodes a GomokuMovePoint message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GomokuMovePoint
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GomokuMovePoint;

            /**
             * Verifies a GomokuMovePoint message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GomokuMovePoint message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GomokuMovePoint
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GomokuMovePoint;

            /**
             * Creates a plain object from a GomokuMovePoint message. Also converts values to other types if specified.
             * @param message GomokuMovePoint
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GomokuMovePoint, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GomokuMovePoint to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GomokuMovePoint
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a GomokuRoomPlayer. */
        interface IGomokuRoomPlayer {

            /** GomokuRoomPlayer brief */
            brief?: (simplegoactor.client.IPlayerBrief|null);

            /** GomokuRoomPlayer color */
            color?: (simplegoactor.client.GomokuColor|null);

            /** GomokuRoomPlayer online */
            online?: (boolean|null);
        }

        /** Represents a GomokuRoomPlayer. */
        class GomokuRoomPlayer implements IGomokuRoomPlayer {

            /**
             * Constructs a new GomokuRoomPlayer.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGomokuRoomPlayer);

            /** GomokuRoomPlayer brief. */
            public brief?: (simplegoactor.client.IPlayerBrief|null);

            /** GomokuRoomPlayer color. */
            public color: simplegoactor.client.GomokuColor;

            /** GomokuRoomPlayer online. */
            public online: boolean;

            /**
             * Creates a new GomokuRoomPlayer instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GomokuRoomPlayer instance
             */
            public static create(properties?: simplegoactor.client.IGomokuRoomPlayer): simplegoactor.client.GomokuRoomPlayer;

            /**
             * Encodes the specified GomokuRoomPlayer message. Does not implicitly {@link simplegoactor.client.GomokuRoomPlayer.verify|verify} messages.
             * @param message GomokuRoomPlayer message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGomokuRoomPlayer, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GomokuRoomPlayer message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuRoomPlayer.verify|verify} messages.
             * @param message GomokuRoomPlayer message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGomokuRoomPlayer, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GomokuRoomPlayer message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GomokuRoomPlayer
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GomokuRoomPlayer;

            /**
             * Decodes a GomokuRoomPlayer message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GomokuRoomPlayer
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GomokuRoomPlayer;

            /**
             * Verifies a GomokuRoomPlayer message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GomokuRoomPlayer message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GomokuRoomPlayer
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GomokuRoomPlayer;

            /**
             * Creates a plain object from a GomokuRoomPlayer message. Also converts values to other types if specified.
             * @param message GomokuRoomPlayer
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GomokuRoomPlayer, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GomokuRoomPlayer to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GomokuRoomPlayer
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }
    }
}
