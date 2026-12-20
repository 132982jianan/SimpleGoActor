/*eslint-disable block-scoped-var, id-length, no-control-regex, no-magic-numbers, no-prototype-builtins, no-redeclare, no-shadow, no-var, sort-vars*/
import * as $protobuf from "protobufjs/minimal";

// Common aliases
const $Reader = $protobuf.Reader, $Writer = $protobuf.Writer, $util = $protobuf.util;

// Exported root namespace
const $root = $protobuf.roots["default"] || ($protobuf.roots["default"] = {});

export const simplegoactor = $root.simplegoactor = (() => {

    /**
     * Namespace simplegoactor.
     * @exports simplegoactor
     * @namespace
     */
    const simplegoactor = {};

    simplegoactor.client = (function() {

        /**
         * Namespace client.
         * @memberof simplegoactor
         * @namespace
         */
        const client = {};

        /**
         * MsgId enum.
         * @name simplegoactor.client.MsgId
         * @enum {number}
         * @property {number} MSG_ID_NONE=0 MSG_ID_NONE value
         * @property {number} HEART_REQ=1001 HEART_REQ value
         * @property {number} HEART_RESP=1002 HEART_RESP value
         * @property {number} ACCOUNT_LOGIN_REQ=1003 ACCOUNT_LOGIN_REQ value
         * @property {number} ACCOUNT_LOGIN_RESP=1004 ACCOUNT_LOGIN_RESP value
         * @property {number} SECTOR_LIST_REQ=1005 SECTOR_LIST_REQ value
         * @property {number} SECTOR_LIST_RESP=1006 SECTOR_LIST_RESP value
         * @property {number} PLAYER_LOGIN_REQ=1007 PLAYER_LOGIN_REQ value
         * @property {number} PLAYER_LOGIN_RESP=1008 PLAYER_LOGIN_RESP value
         * @property {number} DAILY_CLAIM_REQ=1009 DAILY_CLAIM_REQ value
         * @property {number} DAILY_CLAIM_RESP=1010 DAILY_CLAIM_RESP value
         * @property {number} ACCOUNT_LOGOUT_PUSH=1100 ACCOUNT_LOGOUT_PUSH value
         * @property {number} ACCOUNT_FAIL_PUSH=1102 ACCOUNT_FAIL_PUSH value
         * @property {number} PLAYER_INFO_PUSH=1104 PLAYER_INFO_PUSH value
         * @property {number} PLAYER_LOGIN_FINISH_PUSH=1106 PLAYER_LOGIN_FINISH_PUSH value
         * @property {number} GOMOKU_MATCH_START_REQ=2001 GOMOKU_MATCH_START_REQ value
         * @property {number} GOMOKU_MATCH_START_RESP=2002 GOMOKU_MATCH_START_RESP value
         * @property {number} GOMOKU_MATCH_CANCEL_REQ=2003 GOMOKU_MATCH_CANCEL_REQ value
         * @property {number} GOMOKU_MATCH_CANCEL_RESP=2004 GOMOKU_MATCH_CANCEL_RESP value
         * @property {number} GOMOKU_MOVE_REQ=2005 GOMOKU_MOVE_REQ value
         * @property {number} GOMOKU_MOVE_RESP=2006 GOMOKU_MOVE_RESP value
         * @property {number} GOMOKU_RESIGN_REQ=2007 GOMOKU_RESIGN_REQ value
         * @property {number} GOMOKU_RESIGN_RESP=2008 GOMOKU_RESIGN_RESP value
         * @property {number} GOMOKU_DRAW_OFFER_REQ=2009 GOMOKU_DRAW_OFFER_REQ value
         * @property {number} GOMOKU_DRAW_OFFER_RESP=2010 GOMOKU_DRAW_OFFER_RESP value
         * @property {number} GOMOKU_DRAW_RESPOND_REQ=2011 GOMOKU_DRAW_RESPOND_REQ value
         * @property {number} GOMOKU_DRAW_RESPOND_RESP=2012 GOMOKU_DRAW_RESPOND_RESP value
         * @property {number} GOMOKU_MATCH_SUCCESS_PUSH=2100 GOMOKU_MATCH_SUCCESS_PUSH value
         * @property {number} GOMOKU_ROOM_SNAPSHOT_PUSH=2102 GOMOKU_ROOM_SNAPSHOT_PUSH value
         * @property {number} GOMOKU_MOVE_PUSH=2104 GOMOKU_MOVE_PUSH value
         * @property {number} GOMOKU_DRAW_OFFER_PUSH=2106 GOMOKU_DRAW_OFFER_PUSH value
         * @property {number} GOMOKU_DRAW_RESULT_PUSH=2108 GOMOKU_DRAW_RESULT_PUSH value
         * @property {number} GOMOKU_PLAYER_STATUS_PUSH=2110 GOMOKU_PLAYER_STATUS_PUSH value
         * @property {number} GOMOKU_GAME_OVER_PUSH=2112 GOMOKU_GAME_OVER_PUSH value
         */
        client.MsgId = (function() {
            const valuesById = {}, values = Object.create(valuesById);
            values[valuesById[0] = "MSG_ID_NONE"] = 0;
            values[valuesById[1001] = "HEART_REQ"] = 1001;
            values[valuesById[1002] = "HEART_RESP"] = 1002;
            values[valuesById[1003] = "ACCOUNT_LOGIN_REQ"] = 1003;
            values[valuesById[1004] = "ACCOUNT_LOGIN_RESP"] = 1004;
            values[valuesById[1005] = "SECTOR_LIST_REQ"] = 1005;
            values[valuesById[1006] = "SECTOR_LIST_RESP"] = 1006;
            values[valuesById[1007] = "PLAYER_LOGIN_REQ"] = 1007;
            values[valuesById[1008] = "PLAYER_LOGIN_RESP"] = 1008;
            values[valuesById[1009] = "DAILY_CLAIM_REQ"] = 1009;
            values[valuesById[1010] = "DAILY_CLAIM_RESP"] = 1010;
            values[valuesById[1100] = "ACCOUNT_LOGOUT_PUSH"] = 1100;
            values[valuesById[1102] = "ACCOUNT_FAIL_PUSH"] = 1102;
            values[valuesById[1104] = "PLAYER_INFO_PUSH"] = 1104;
            values[valuesById[1106] = "PLAYER_LOGIN_FINISH_PUSH"] = 1106;
            values[valuesById[2001] = "GOMOKU_MATCH_START_REQ"] = 2001;
            values[valuesById[2002] = "GOMOKU_MATCH_START_RESP"] = 2002;
            values[valuesById[2003] = "GOMOKU_MATCH_CANCEL_REQ"] = 2003;
            values[valuesById[2004] = "GOMOKU_MATCH_CANCEL_RESP"] = 2004;
            values[valuesById[2005] = "GOMOKU_MOVE_REQ"] = 2005;
            values[valuesById[2006] = "GOMOKU_MOVE_RESP"] = 2006;
            values[valuesById[2007] = "GOMOKU_RESIGN_REQ"] = 2007;
            values[valuesById[2008] = "GOMOKU_RESIGN_RESP"] = 2008;
            values[valuesById[2009] = "GOMOKU_DRAW_OFFER_REQ"] = 2009;
            values[valuesById[2010] = "GOMOKU_DRAW_OFFER_RESP"] = 2010;
            values[valuesById[2011] = "GOMOKU_DRAW_RESPOND_REQ"] = 2011;
            values[valuesById[2012] = "GOMOKU_DRAW_RESPOND_RESP"] = 2012;
            values[valuesById[2100] = "GOMOKU_MATCH_SUCCESS_PUSH"] = 2100;
            values[valuesById[2102] = "GOMOKU_ROOM_SNAPSHOT_PUSH"] = 2102;
            values[valuesById[2104] = "GOMOKU_MOVE_PUSH"] = 2104;
            values[valuesById[2106] = "GOMOKU_DRAW_OFFER_PUSH"] = 2106;
            values[valuesById[2108] = "GOMOKU_DRAW_RESULT_PUSH"] = 2108;
            values[valuesById[2110] = "GOMOKU_PLAYER_STATUS_PUSH"] = 2110;
            values[valuesById[2112] = "GOMOKU_GAME_OVER_PUSH"] = 2112;
            return values;
        })();

        /**
         * ErrorCode enum.
         * @name simplegoactor.client.ErrorCode
         * @enum {number}
         * @property {number} ERROR_CODE_OK=0 ERROR_CODE_OK value
         * @property {number} ERROR_CODE_UNKNOWN=1 ERROR_CODE_UNKNOWN value
         * @property {number} ERROR_CODE_INVALID_PARAM=2 ERROR_CODE_INVALID_PARAM value
         * @property {number} ERROR_CODE_NOT_LOGGED_IN=3 ERROR_CODE_NOT_LOGGED_IN value
         * @property {number} ERROR_CODE_SERVICE_UNAVAILABLE=4 ERROR_CODE_SERVICE_UNAVAILABLE value
         * @property {number} LOGIN_ALREADY_LOGIN=101 LOGIN_ALREADY_LOGIN value
         * @property {number} LOGIN_INVALID_ACCOUNT=102 LOGIN_INVALID_ACCOUNT value
         * @property {number} LOGIN_SECTOR_NOT_FOUND=103 LOGIN_SECTOR_NOT_FOUND value
         * @property {number} LOGIN_PLAYER_ALREADY_ONLINE=104 LOGIN_PLAYER_ALREADY_ONLINE value
         * @property {number} DAILY_ALREADY_CLAIMED=201 DAILY_ALREADY_CLAIMED value
         * @property {number} BEANS_NOT_ENOUGH=202 BEANS_NOT_ENOUGH value
         * @property {number} GOMOKU_ALREADY_MATCHING=301 GOMOKU_ALREADY_MATCHING value
         * @property {number} GOMOKU_NOT_MATCHING=302 GOMOKU_NOT_MATCHING value
         * @property {number} GOMOKU_ALREADY_IN_ROOM=303 GOMOKU_ALREADY_IN_ROOM value
         * @property {number} GOMOKU_NOT_IN_ROOM=304 GOMOKU_NOT_IN_ROOM value
         * @property {number} GOMOKU_ROOM_NOT_FOUND=305 GOMOKU_ROOM_NOT_FOUND value
         * @property {number} GOMOKU_NOT_YOUR_TURN=306 GOMOKU_NOT_YOUR_TURN value
         * @property {number} GOMOKU_CELL_OCCUPIED=307 GOMOKU_CELL_OCCUPIED value
         * @property {number} GOMOKU_GAME_ALREADY_OVER=308 GOMOKU_GAME_ALREADY_OVER value
         * @property {number} GOMOKU_DRAW_ALREADY_PENDING=309 GOMOKU_DRAW_ALREADY_PENDING value
         * @property {number} GOMOKU_DRAW_NOT_PENDING=310 GOMOKU_DRAW_NOT_PENDING value
         * @property {number} GOMOKU_DRAW_CANNOT_RESPOND_SELF=311 GOMOKU_DRAW_CANNOT_RESPOND_SELF value
         */
        client.ErrorCode = (function() {
            const valuesById = {}, values = Object.create(valuesById);
            values[valuesById[0] = "ERROR_CODE_OK"] = 0;
            values[valuesById[1] = "ERROR_CODE_UNKNOWN"] = 1;
            values[valuesById[2] = "ERROR_CODE_INVALID_PARAM"] = 2;
            values[valuesById[3] = "ERROR_CODE_NOT_LOGGED_IN"] = 3;
            values[valuesById[4] = "ERROR_CODE_SERVICE_UNAVAILABLE"] = 4;
            values[valuesById[101] = "LOGIN_ALREADY_LOGIN"] = 101;
            values[valuesById[102] = "LOGIN_INVALID_ACCOUNT"] = 102;
            values[valuesById[103] = "LOGIN_SECTOR_NOT_FOUND"] = 103;
            values[valuesById[104] = "LOGIN_PLAYER_ALREADY_ONLINE"] = 104;
            values[valuesById[201] = "DAILY_ALREADY_CLAIMED"] = 201;
            values[valuesById[202] = "BEANS_NOT_ENOUGH"] = 202;
            values[valuesById[301] = "GOMOKU_ALREADY_MATCHING"] = 301;
            values[valuesById[302] = "GOMOKU_NOT_MATCHING"] = 302;
            values[valuesById[303] = "GOMOKU_ALREADY_IN_ROOM"] = 303;
            values[valuesById[304] = "GOMOKU_NOT_IN_ROOM"] = 304;
            values[valuesById[305] = "GOMOKU_ROOM_NOT_FOUND"] = 305;
            values[valuesById[306] = "GOMOKU_NOT_YOUR_TURN"] = 306;
            values[valuesById[307] = "GOMOKU_CELL_OCCUPIED"] = 307;
            values[valuesById[308] = "GOMOKU_GAME_ALREADY_OVER"] = 308;
            values[valuesById[309] = "GOMOKU_DRAW_ALREADY_PENDING"] = 309;
            values[valuesById[310] = "GOMOKU_DRAW_NOT_PENDING"] = 310;
            values[valuesById[311] = "GOMOKU_DRAW_CANNOT_RESPOND_SELF"] = 311;
            return values;
        })();

        client.ClientMsg = (function() {

            /**
             * Properties of a ClientMsg.
             * @memberof simplegoactor.client
             * @interface IClientMsg
             * @property {number|null} [msg_id] ClientMsg msg_id
             * @property {number|null} [seq] ClientMsg seq
             * @property {Uint8Array|null} [body] ClientMsg body
             */

            /**
             * Constructs a new ClientMsg.
             * @memberof simplegoactor.client
             * @classdesc Represents a ClientMsg.
             * @implements IClientMsg
             * @constructor
             * @param {simplegoactor.client.IClientMsg=} [properties] Properties to set
             */
            function ClientMsg(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * ClientMsg msg_id.
             * @member {number} msg_id
             * @memberof simplegoactor.client.ClientMsg
             * @instance
             */
            ClientMsg.prototype.msg_id = 0;

            /**
             * ClientMsg seq.
             * @member {number} seq
             * @memberof simplegoactor.client.ClientMsg
             * @instance
             */
            ClientMsg.prototype.seq = 0;

            /**
             * ClientMsg body.
             * @member {Uint8Array} body
             * @memberof simplegoactor.client.ClientMsg
             * @instance
             */
            ClientMsg.prototype.body = $util.newBuffer([]);

            /**
             * Creates a new ClientMsg instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.ClientMsg
             * @static
             * @param {simplegoactor.client.IClientMsg=} [properties] Properties to set
             * @returns {simplegoactor.client.ClientMsg} ClientMsg instance
             */
            ClientMsg.create = function create(properties) {
                return new ClientMsg(properties);
            };

            /**
             * Encodes the specified ClientMsg message. Does not implicitly {@link simplegoactor.client.ClientMsg.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.ClientMsg
             * @static
             * @param {simplegoactor.client.IClientMsg} message ClientMsg message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            ClientMsg.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.msg_id != null && Object.hasOwnProperty.call(message, "msg_id"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int32(message.msg_id);
                if (message.seq != null && Object.hasOwnProperty.call(message, "seq"))
                    writer.uint32(/* id 2, wireType 0 =*/16).int32(message.seq);
                if (message.body != null && Object.hasOwnProperty.call(message, "body"))
                    writer.uint32(/* id 3, wireType 2 =*/26).bytes(message.body);
                return writer;
            };

            /**
             * Encodes the specified ClientMsg message, length delimited. Does not implicitly {@link simplegoactor.client.ClientMsg.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.ClientMsg
             * @static
             * @param {simplegoactor.client.IClientMsg} message ClientMsg message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            ClientMsg.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a ClientMsg message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.ClientMsg
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.ClientMsg} ClientMsg
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            ClientMsg.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.ClientMsg();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.msg_id = reader.int32();
                            break;
                        }
                    case 2: {
                            message.seq = reader.int32();
                            break;
                        }
                    case 3: {
                            message.body = reader.bytes();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a ClientMsg message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.ClientMsg
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.ClientMsg} ClientMsg
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            ClientMsg.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a ClientMsg message.
             * @function verify
             * @memberof simplegoactor.client.ClientMsg
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            ClientMsg.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.msg_id != null && Object.hasOwnProperty.call(message, "msg_id"))
                    if (!$util.isInteger(message.msg_id))
                        return "msg_id: integer expected";
                if (message.seq != null && Object.hasOwnProperty.call(message, "seq"))
                    if (!$util.isInteger(message.seq))
                        return "seq: integer expected";
                if (message.body != null && Object.hasOwnProperty.call(message, "body"))
                    if (!(message.body && typeof message.body.length === "number" || $util.isString(message.body)))
                        return "body: buffer expected";
                return null;
            };

            /**
             * Creates a ClientMsg message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.ClientMsg
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.ClientMsg} ClientMsg
             */
            ClientMsg.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.ClientMsg)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.ClientMsg: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.ClientMsg();
                if (object.msg_id != null)
                    message.msg_id = object.msg_id | 0;
                if (object.seq != null)
                    message.seq = object.seq | 0;
                if (object.body != null)
                    if (typeof object.body === "string")
                        $util.base64.decode(object.body, message.body = $util.newBuffer($util.base64.length(object.body)), 0);
                    else if (object.body.length >= 0)
                        message.body = object.body;
                return message;
            };

            /**
             * Creates a plain object from a ClientMsg message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.ClientMsg
             * @static
             * @param {simplegoactor.client.ClientMsg} message ClientMsg
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            ClientMsg.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults) {
                    object.msg_id = 0;
                    object.seq = 0;
                    if (options.bytes === String)
                        object.body = "";
                    else {
                        object.body = [];
                        if (options.bytes !== Array)
                            object.body = $util.newBuffer(object.body);
                    }
                }
                if (message.msg_id != null && Object.hasOwnProperty.call(message, "msg_id"))
                    object.msg_id = message.msg_id;
                if (message.seq != null && Object.hasOwnProperty.call(message, "seq"))
                    object.seq = message.seq;
                if (message.body != null && Object.hasOwnProperty.call(message, "body"))
                    object.body = options.bytes === String ? $util.base64.encode(message.body, 0, message.body.length) : options.bytes === Array ? Array.prototype.slice.call(message.body) : message.body;
                return object;
            };

            /**
             * Converts this ClientMsg to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.ClientMsg
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            ClientMsg.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for ClientMsg
             * @function getTypeUrl
             * @memberof simplegoactor.client.ClientMsg
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            ClientMsg.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.ClientMsg";
            };

            return ClientMsg;
        })();

        /**
         * LoginType enum.
         * @name simplegoactor.client.LoginType
         * @enum {number}
         * @property {number} LOGIN_TYPE_NONE=0 LOGIN_TYPE_NONE value
         * @property {number} LOGIN_TYPE_DEBUG=1 LOGIN_TYPE_DEBUG value
         */
        client.LoginType = (function() {
            const valuesById = {}, values = Object.create(valuesById);
            values[valuesById[0] = "LOGIN_TYPE_NONE"] = 0;
            values[valuesById[1] = "LOGIN_TYPE_DEBUG"] = 1;
            return values;
        })();

        client.PlayerBrief = (function() {

            /**
             * Properties of a PlayerBrief.
             * @memberof simplegoactor.client
             * @interface IPlayerBrief
             * @property {number|Long|null} [player_id] PlayerBrief player_id
             * @property {string|null} [nickname] PlayerBrief nickname
             * @property {number|null} [score] PlayerBrief score
             */

            /**
             * Constructs a new PlayerBrief.
             * @memberof simplegoactor.client
             * @classdesc Represents a PlayerBrief.
             * @implements IPlayerBrief
             * @constructor
             * @param {simplegoactor.client.IPlayerBrief=} [properties] Properties to set
             */
            function PlayerBrief(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * PlayerBrief player_id.
             * @member {number|Long} player_id
             * @memberof simplegoactor.client.PlayerBrief
             * @instance
             */
            PlayerBrief.prototype.player_id = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * PlayerBrief nickname.
             * @member {string} nickname
             * @memberof simplegoactor.client.PlayerBrief
             * @instance
             */
            PlayerBrief.prototype.nickname = "";

            /**
             * PlayerBrief score.
             * @member {number} score
             * @memberof simplegoactor.client.PlayerBrief
             * @instance
             */
            PlayerBrief.prototype.score = 0;

            /**
             * Creates a new PlayerBrief instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.PlayerBrief
             * @static
             * @param {simplegoactor.client.IPlayerBrief=} [properties] Properties to set
             * @returns {simplegoactor.client.PlayerBrief} PlayerBrief instance
             */
            PlayerBrief.create = function create(properties) {
                return new PlayerBrief(properties);
            };

            /**
             * Encodes the specified PlayerBrief message. Does not implicitly {@link simplegoactor.client.PlayerBrief.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.PlayerBrief
             * @static
             * @param {simplegoactor.client.IPlayerBrief} message PlayerBrief message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            PlayerBrief.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.player_id != null && Object.hasOwnProperty.call(message, "player_id"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int64(message.player_id);
                if (message.nickname != null && Object.hasOwnProperty.call(message, "nickname"))
                    writer.uint32(/* id 2, wireType 2 =*/18).string(message.nickname);
                if (message.score != null && Object.hasOwnProperty.call(message, "score"))
                    writer.uint32(/* id 3, wireType 0 =*/24).int32(message.score);
                return writer;
            };

            /**
             * Encodes the specified PlayerBrief message, length delimited. Does not implicitly {@link simplegoactor.client.PlayerBrief.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.PlayerBrief
             * @static
             * @param {simplegoactor.client.IPlayerBrief} message PlayerBrief message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            PlayerBrief.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a PlayerBrief message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.PlayerBrief
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.PlayerBrief} PlayerBrief
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            PlayerBrief.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.PlayerBrief();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.player_id = reader.int64();
                            break;
                        }
                    case 2: {
                            message.nickname = reader.string();
                            break;
                        }
                    case 3: {
                            message.score = reader.int32();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a PlayerBrief message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.PlayerBrief
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.PlayerBrief} PlayerBrief
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            PlayerBrief.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a PlayerBrief message.
             * @function verify
             * @memberof simplegoactor.client.PlayerBrief
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            PlayerBrief.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.player_id != null && Object.hasOwnProperty.call(message, "player_id"))
                    if (!$util.isInteger(message.player_id) && !(message.player_id && $util.isInteger(message.player_id.low) && $util.isInteger(message.player_id.high)))
                        return "player_id: integer|Long expected";
                if (message.nickname != null && Object.hasOwnProperty.call(message, "nickname"))
                    if (!$util.isString(message.nickname))
                        return "nickname: string expected";
                if (message.score != null && Object.hasOwnProperty.call(message, "score"))
                    if (!$util.isInteger(message.score))
                        return "score: integer expected";
                return null;
            };

            /**
             * Creates a PlayerBrief message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.PlayerBrief
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.PlayerBrief} PlayerBrief
             */
            PlayerBrief.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.PlayerBrief)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.PlayerBrief: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.PlayerBrief();
                if (object.player_id != null)
                    if ($util.Long)
                        message.player_id = $util.Long.fromValue(object.player_id, false);
                    else if (typeof object.player_id === "string")
                        message.player_id = parseInt(object.player_id, 10);
                    else if (typeof object.player_id === "number")
                        message.player_id = object.player_id;
                    else if (typeof object.player_id === "object")
                        message.player_id = new $util.LongBits(object.player_id.low >>> 0, object.player_id.high >>> 0).toNumber();
                if (object.nickname != null)
                    message.nickname = String(object.nickname);
                if (object.score != null)
                    message.score = object.score | 0;
                return message;
            };

            /**
             * Creates a plain object from a PlayerBrief message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.PlayerBrief
             * @static
             * @param {simplegoactor.client.PlayerBrief} message PlayerBrief
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            PlayerBrief.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults) {
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.player_id = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.player_id = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                    object.nickname = "";
                    object.score = 0;
                }
                if (message.player_id != null && Object.hasOwnProperty.call(message, "player_id"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.player_id = typeof message.player_id === "number" ? BigInt(message.player_id) : $util.Long.fromBits(message.player_id.low >>> 0, message.player_id.high >>> 0, false).toBigInt();
                    else if (typeof message.player_id === "number")
                        object.player_id = options.longs === String ? String(message.player_id) : message.player_id;
                    else
                        object.player_id = options.longs === String ? $util.Long.prototype.toString.call(message.player_id) : options.longs === Number ? new $util.LongBits(message.player_id.low >>> 0, message.player_id.high >>> 0).toNumber() : message.player_id;
                if (message.nickname != null && Object.hasOwnProperty.call(message, "nickname"))
                    object.nickname = message.nickname;
                if (message.score != null && Object.hasOwnProperty.call(message, "score"))
                    object.score = message.score;
                return object;
            };

            /**
             * Converts this PlayerBrief to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.PlayerBrief
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            PlayerBrief.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for PlayerBrief
             * @function getTypeUrl
             * @memberof simplegoactor.client.PlayerBrief
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            PlayerBrief.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.PlayerBrief";
            };

            return PlayerBrief;
        })();

        client.SectorInfo = (function() {

            /**
             * Properties of a SectorInfo.
             * @memberof simplegoactor.client
             * @interface ISectorInfo
             * @property {number|null} [sector_id] SectorInfo sector_id
             * @property {string|null} [name] SectorInfo name
             * @property {number|null} [status] SectorInfo status
             */

            /**
             * Constructs a new SectorInfo.
             * @memberof simplegoactor.client
             * @classdesc Represents a SectorInfo.
             * @implements ISectorInfo
             * @constructor
             * @param {simplegoactor.client.ISectorInfo=} [properties] Properties to set
             */
            function SectorInfo(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * SectorInfo sector_id.
             * @member {number} sector_id
             * @memberof simplegoactor.client.SectorInfo
             * @instance
             */
            SectorInfo.prototype.sector_id = 0;

            /**
             * SectorInfo name.
             * @member {string} name
             * @memberof simplegoactor.client.SectorInfo
             * @instance
             */
            SectorInfo.prototype.name = "";

            /**
             * SectorInfo status.
             * @member {number} status
             * @memberof simplegoactor.client.SectorInfo
             * @instance
             */
            SectorInfo.prototype.status = 0;

            /**
             * Creates a new SectorInfo instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.SectorInfo
             * @static
             * @param {simplegoactor.client.ISectorInfo=} [properties] Properties to set
             * @returns {simplegoactor.client.SectorInfo} SectorInfo instance
             */
            SectorInfo.create = function create(properties) {
                return new SectorInfo(properties);
            };

            /**
             * Encodes the specified SectorInfo message. Does not implicitly {@link simplegoactor.client.SectorInfo.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.SectorInfo
             * @static
             * @param {simplegoactor.client.ISectorInfo} message SectorInfo message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            SectorInfo.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.sector_id != null && Object.hasOwnProperty.call(message, "sector_id"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int32(message.sector_id);
                if (message.name != null && Object.hasOwnProperty.call(message, "name"))
                    writer.uint32(/* id 2, wireType 2 =*/18).string(message.name);
                if (message.status != null && Object.hasOwnProperty.call(message, "status"))
                    writer.uint32(/* id 3, wireType 0 =*/24).int32(message.status);
                return writer;
            };

            /**
             * Encodes the specified SectorInfo message, length delimited. Does not implicitly {@link simplegoactor.client.SectorInfo.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.SectorInfo
             * @static
             * @param {simplegoactor.client.ISectorInfo} message SectorInfo message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            SectorInfo.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a SectorInfo message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.SectorInfo
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.SectorInfo} SectorInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            SectorInfo.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.SectorInfo();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.sector_id = reader.int32();
                            break;
                        }
                    case 2: {
                            message.name = reader.string();
                            break;
                        }
                    case 3: {
                            message.status = reader.int32();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a SectorInfo message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.SectorInfo
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.SectorInfo} SectorInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            SectorInfo.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a SectorInfo message.
             * @function verify
             * @memberof simplegoactor.client.SectorInfo
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            SectorInfo.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.sector_id != null && Object.hasOwnProperty.call(message, "sector_id"))
                    if (!$util.isInteger(message.sector_id))
                        return "sector_id: integer expected";
                if (message.name != null && Object.hasOwnProperty.call(message, "name"))
                    if (!$util.isString(message.name))
                        return "name: string expected";
                if (message.status != null && Object.hasOwnProperty.call(message, "status"))
                    if (!$util.isInteger(message.status))
                        return "status: integer expected";
                return null;
            };

            /**
             * Creates a SectorInfo message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.SectorInfo
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.SectorInfo} SectorInfo
             */
            SectorInfo.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.SectorInfo)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.SectorInfo: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.SectorInfo();
                if (object.sector_id != null)
                    message.sector_id = object.sector_id | 0;
                if (object.name != null)
                    message.name = String(object.name);
                if (object.status != null)
                    message.status = object.status | 0;
                return message;
            };

            /**
             * Creates a plain object from a SectorInfo message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.SectorInfo
             * @static
             * @param {simplegoactor.client.SectorInfo} message SectorInfo
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            SectorInfo.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults) {
                    object.sector_id = 0;
                    object.name = "";
                    object.status = 0;
                }
                if (message.sector_id != null && Object.hasOwnProperty.call(message, "sector_id"))
                    object.sector_id = message.sector_id;
                if (message.name != null && Object.hasOwnProperty.call(message, "name"))
                    object.name = message.name;
                if (message.status != null && Object.hasOwnProperty.call(message, "status"))
                    object.status = message.status;
                return object;
            };

            /**
             * Converts this SectorInfo to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.SectorInfo
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            SectorInfo.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for SectorInfo
             * @function getTypeUrl
             * @memberof simplegoactor.client.SectorInfo
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            SectorInfo.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.SectorInfo";
            };

            return SectorInfo;
        })();

        client.HeartReq = (function() {

            /**
             * Properties of a HeartReq.
             * @memberof simplegoactor.client
             * @interface IHeartReq
             * @property {number|Long|null} [client_time] HeartReq client_time
             */

            /**
             * Constructs a new HeartReq.
             * @memberof simplegoactor.client
             * @classdesc Represents a HeartReq.
             * @implements IHeartReq
             * @constructor
             * @param {simplegoactor.client.IHeartReq=} [properties] Properties to set
             */
            function HeartReq(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * HeartReq client_time.
             * @member {number|Long} client_time
             * @memberof simplegoactor.client.HeartReq
             * @instance
             */
            HeartReq.prototype.client_time = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * Creates a new HeartReq instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.HeartReq
             * @static
             * @param {simplegoactor.client.IHeartReq=} [properties] Properties to set
             * @returns {simplegoactor.client.HeartReq} HeartReq instance
             */
            HeartReq.create = function create(properties) {
                return new HeartReq(properties);
            };

            /**
             * Encodes the specified HeartReq message. Does not implicitly {@link simplegoactor.client.HeartReq.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.HeartReq
             * @static
             * @param {simplegoactor.client.IHeartReq} message HeartReq message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            HeartReq.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.client_time != null && Object.hasOwnProperty.call(message, "client_time"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int64(message.client_time);
                return writer;
            };

            /**
             * Encodes the specified HeartReq message, length delimited. Does not implicitly {@link simplegoactor.client.HeartReq.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.HeartReq
             * @static
             * @param {simplegoactor.client.IHeartReq} message HeartReq message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            HeartReq.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a HeartReq message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.HeartReq
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.HeartReq} HeartReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            HeartReq.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.HeartReq();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.client_time = reader.int64();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a HeartReq message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.HeartReq
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.HeartReq} HeartReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            HeartReq.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a HeartReq message.
             * @function verify
             * @memberof simplegoactor.client.HeartReq
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            HeartReq.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.client_time != null && Object.hasOwnProperty.call(message, "client_time"))
                    if (!$util.isInteger(message.client_time) && !(message.client_time && $util.isInteger(message.client_time.low) && $util.isInteger(message.client_time.high)))
                        return "client_time: integer|Long expected";
                return null;
            };

            /**
             * Creates a HeartReq message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.HeartReq
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.HeartReq} HeartReq
             */
            HeartReq.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.HeartReq)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.HeartReq: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.HeartReq();
                if (object.client_time != null)
                    if ($util.Long)
                        message.client_time = $util.Long.fromValue(object.client_time, false);
                    else if (typeof object.client_time === "string")
                        message.client_time = parseInt(object.client_time, 10);
                    else if (typeof object.client_time === "number")
                        message.client_time = object.client_time;
                    else if (typeof object.client_time === "object")
                        message.client_time = new $util.LongBits(object.client_time.low >>> 0, object.client_time.high >>> 0).toNumber();
                return message;
            };

            /**
             * Creates a plain object from a HeartReq message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.HeartReq
             * @static
             * @param {simplegoactor.client.HeartReq} message HeartReq
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            HeartReq.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults)
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.client_time = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.client_time = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                if (message.client_time != null && Object.hasOwnProperty.call(message, "client_time"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.client_time = typeof message.client_time === "number" ? BigInt(message.client_time) : $util.Long.fromBits(message.client_time.low >>> 0, message.client_time.high >>> 0, false).toBigInt();
                    else if (typeof message.client_time === "number")
                        object.client_time = options.longs === String ? String(message.client_time) : message.client_time;
                    else
                        object.client_time = options.longs === String ? $util.Long.prototype.toString.call(message.client_time) : options.longs === Number ? new $util.LongBits(message.client_time.low >>> 0, message.client_time.high >>> 0).toNumber() : message.client_time;
                return object;
            };

            /**
             * Converts this HeartReq to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.HeartReq
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            HeartReq.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for HeartReq
             * @function getTypeUrl
             * @memberof simplegoactor.client.HeartReq
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            HeartReq.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.HeartReq";
            };

            return HeartReq;
        })();

        client.HeartResp = (function() {

            /**
             * Properties of a HeartResp.
             * @memberof simplegoactor.client
             * @interface IHeartResp
             * @property {simplegoactor.client.ErrorCode|null} [code] HeartResp code
             * @property {number|Long|null} [server_time] HeartResp server_time
             */

            /**
             * Constructs a new HeartResp.
             * @memberof simplegoactor.client
             * @classdesc Represents a HeartResp.
             * @implements IHeartResp
             * @constructor
             * @param {simplegoactor.client.IHeartResp=} [properties] Properties to set
             */
            function HeartResp(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * HeartResp code.
             * @member {simplegoactor.client.ErrorCode} code
             * @memberof simplegoactor.client.HeartResp
             * @instance
             */
            HeartResp.prototype.code = 0;

            /**
             * HeartResp server_time.
             * @member {number|Long} server_time
             * @memberof simplegoactor.client.HeartResp
             * @instance
             */
            HeartResp.prototype.server_time = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * Creates a new HeartResp instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.HeartResp
             * @static
             * @param {simplegoactor.client.IHeartResp=} [properties] Properties to set
             * @returns {simplegoactor.client.HeartResp} HeartResp instance
             */
            HeartResp.create = function create(properties) {
                return new HeartResp(properties);
            };

            /**
             * Encodes the specified HeartResp message. Does not implicitly {@link simplegoactor.client.HeartResp.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.HeartResp
             * @static
             * @param {simplegoactor.client.IHeartResp} message HeartResp message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            HeartResp.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int32(message.code);
                if (message.server_time != null && Object.hasOwnProperty.call(message, "server_time"))
                    writer.uint32(/* id 2, wireType 0 =*/16).int64(message.server_time);
                return writer;
            };

            /**
             * Encodes the specified HeartResp message, length delimited. Does not implicitly {@link simplegoactor.client.HeartResp.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.HeartResp
             * @static
             * @param {simplegoactor.client.IHeartResp} message HeartResp message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            HeartResp.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a HeartResp message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.HeartResp
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.HeartResp} HeartResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            HeartResp.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.HeartResp();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.code = reader.int32();
                            break;
                        }
                    case 2: {
                            message.server_time = reader.int64();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a HeartResp message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.HeartResp
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.HeartResp} HeartResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            HeartResp.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a HeartResp message.
             * @function verify
             * @memberof simplegoactor.client.HeartResp
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            HeartResp.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    switch (message.code) {
                    default:
                        return "code: enum value expected";
                    case 0:
                    case 1:
                    case 2:
                    case 3:
                    case 4:
                    case 101:
                    case 102:
                    case 103:
                    case 104:
                    case 201:
                    case 202:
                    case 301:
                    case 302:
                    case 303:
                    case 304:
                    case 305:
                    case 306:
                    case 307:
                    case 308:
                    case 309:
                    case 310:
                    case 311:
                        break;
                    }
                if (message.server_time != null && Object.hasOwnProperty.call(message, "server_time"))
                    if (!$util.isInteger(message.server_time) && !(message.server_time && $util.isInteger(message.server_time.low) && $util.isInteger(message.server_time.high)))
                        return "server_time: integer|Long expected";
                return null;
            };

            /**
             * Creates a HeartResp message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.HeartResp
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.HeartResp} HeartResp
             */
            HeartResp.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.HeartResp)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.HeartResp: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.HeartResp();
                switch (object.code) {
                default:
                    if (typeof object.code === "number") {
                        message.code = object.code;
                        break;
                    }
                    break;
                case "ERROR_CODE_OK":
                case 0:
                    message.code = 0;
                    break;
                case "ERROR_CODE_UNKNOWN":
                case 1:
                    message.code = 1;
                    break;
                case "ERROR_CODE_INVALID_PARAM":
                case 2:
                    message.code = 2;
                    break;
                case "ERROR_CODE_NOT_LOGGED_IN":
                case 3:
                    message.code = 3;
                    break;
                case "ERROR_CODE_SERVICE_UNAVAILABLE":
                case 4:
                    message.code = 4;
                    break;
                case "LOGIN_ALREADY_LOGIN":
                case 101:
                    message.code = 101;
                    break;
                case "LOGIN_INVALID_ACCOUNT":
                case 102:
                    message.code = 102;
                    break;
                case "LOGIN_SECTOR_NOT_FOUND":
                case 103:
                    message.code = 103;
                    break;
                case "LOGIN_PLAYER_ALREADY_ONLINE":
                case 104:
                    message.code = 104;
                    break;
                case "DAILY_ALREADY_CLAIMED":
                case 201:
                    message.code = 201;
                    break;
                case "BEANS_NOT_ENOUGH":
                case 202:
                    message.code = 202;
                    break;
                case "GOMOKU_ALREADY_MATCHING":
                case 301:
                    message.code = 301;
                    break;
                case "GOMOKU_NOT_MATCHING":
                case 302:
                    message.code = 302;
                    break;
                case "GOMOKU_ALREADY_IN_ROOM":
                case 303:
                    message.code = 303;
                    break;
                case "GOMOKU_NOT_IN_ROOM":
                case 304:
                    message.code = 304;
                    break;
                case "GOMOKU_ROOM_NOT_FOUND":
                case 305:
                    message.code = 305;
                    break;
                case "GOMOKU_NOT_YOUR_TURN":
                case 306:
                    message.code = 306;
                    break;
                case "GOMOKU_CELL_OCCUPIED":
                case 307:
                    message.code = 307;
                    break;
                case "GOMOKU_GAME_ALREADY_OVER":
                case 308:
                    message.code = 308;
                    break;
                case "GOMOKU_DRAW_ALREADY_PENDING":
                case 309:
                    message.code = 309;
                    break;
                case "GOMOKU_DRAW_NOT_PENDING":
                case 310:
                    message.code = 310;
                    break;
                case "GOMOKU_DRAW_CANNOT_RESPOND_SELF":
                case 311:
                    message.code = 311;
                    break;
                }
                if (object.server_time != null)
                    if ($util.Long)
                        message.server_time = $util.Long.fromValue(object.server_time, false);
                    else if (typeof object.server_time === "string")
                        message.server_time = parseInt(object.server_time, 10);
                    else if (typeof object.server_time === "number")
                        message.server_time = object.server_time;
                    else if (typeof object.server_time === "object")
                        message.server_time = new $util.LongBits(object.server_time.low >>> 0, object.server_time.high >>> 0).toNumber();
                return message;
            };

            /**
             * Creates a plain object from a HeartResp message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.HeartResp
             * @static
             * @param {simplegoactor.client.HeartResp} message HeartResp
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            HeartResp.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults) {
                    object.code = options.enums === String ? "ERROR_CODE_OK" : 0;
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.server_time = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.server_time = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                }
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    object.code = options.enums === String ? $root.simplegoactor.client.ErrorCode[message.code] === undefined ? message.code : $root.simplegoactor.client.ErrorCode[message.code] : message.code;
                if (message.server_time != null && Object.hasOwnProperty.call(message, "server_time"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.server_time = typeof message.server_time === "number" ? BigInt(message.server_time) : $util.Long.fromBits(message.server_time.low >>> 0, message.server_time.high >>> 0, false).toBigInt();
                    else if (typeof message.server_time === "number")
                        object.server_time = options.longs === String ? String(message.server_time) : message.server_time;
                    else
                        object.server_time = options.longs === String ? $util.Long.prototype.toString.call(message.server_time) : options.longs === Number ? new $util.LongBits(message.server_time.low >>> 0, message.server_time.high >>> 0).toNumber() : message.server_time;
                return object;
            };

            /**
             * Converts this HeartResp to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.HeartResp
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            HeartResp.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for HeartResp
             * @function getTypeUrl
             * @memberof simplegoactor.client.HeartResp
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            HeartResp.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.HeartResp";
            };

            return HeartResp;
        })();

        client.AccountLoginReq = (function() {

            /**
             * Properties of an AccountLoginReq.
             * @memberof simplegoactor.client
             * @interface IAccountLoginReq
             * @property {simplegoactor.client.LoginType|null} [login_type] AccountLoginReq login_type
             * @property {string|null} [account] AccountLoginReq account
             */

            /**
             * Constructs a new AccountLoginReq.
             * @memberof simplegoactor.client
             * @classdesc Represents an AccountLoginReq.
             * @implements IAccountLoginReq
             * @constructor
             * @param {simplegoactor.client.IAccountLoginReq=} [properties] Properties to set
             */
            function AccountLoginReq(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * AccountLoginReq login_type.
             * @member {simplegoactor.client.LoginType} login_type
             * @memberof simplegoactor.client.AccountLoginReq
             * @instance
             */
            AccountLoginReq.prototype.login_type = 0;

            /**
             * AccountLoginReq account.
             * @member {string} account
             * @memberof simplegoactor.client.AccountLoginReq
             * @instance
             */
            AccountLoginReq.prototype.account = "";

            /**
             * Creates a new AccountLoginReq instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.AccountLoginReq
             * @static
             * @param {simplegoactor.client.IAccountLoginReq=} [properties] Properties to set
             * @returns {simplegoactor.client.AccountLoginReq} AccountLoginReq instance
             */
            AccountLoginReq.create = function create(properties) {
                return new AccountLoginReq(properties);
            };

            /**
             * Encodes the specified AccountLoginReq message. Does not implicitly {@link simplegoactor.client.AccountLoginReq.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.AccountLoginReq
             * @static
             * @param {simplegoactor.client.IAccountLoginReq} message AccountLoginReq message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            AccountLoginReq.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.login_type != null && Object.hasOwnProperty.call(message, "login_type"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int32(message.login_type);
                if (message.account != null && Object.hasOwnProperty.call(message, "account"))
                    writer.uint32(/* id 2, wireType 2 =*/18).string(message.account);
                return writer;
            };

            /**
             * Encodes the specified AccountLoginReq message, length delimited. Does not implicitly {@link simplegoactor.client.AccountLoginReq.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.AccountLoginReq
             * @static
             * @param {simplegoactor.client.IAccountLoginReq} message AccountLoginReq message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            AccountLoginReq.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes an AccountLoginReq message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.AccountLoginReq
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.AccountLoginReq} AccountLoginReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            AccountLoginReq.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.AccountLoginReq();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.login_type = reader.int32();
                            break;
                        }
                    case 2: {
                            message.account = reader.string();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes an AccountLoginReq message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.AccountLoginReq
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.AccountLoginReq} AccountLoginReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            AccountLoginReq.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies an AccountLoginReq message.
             * @function verify
             * @memberof simplegoactor.client.AccountLoginReq
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            AccountLoginReq.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.login_type != null && Object.hasOwnProperty.call(message, "login_type"))
                    switch (message.login_type) {
                    default:
                        return "login_type: enum value expected";
                    case 0:
                    case 1:
                        break;
                    }
                if (message.account != null && Object.hasOwnProperty.call(message, "account"))
                    if (!$util.isString(message.account))
                        return "account: string expected";
                return null;
            };

            /**
             * Creates an AccountLoginReq message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.AccountLoginReq
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.AccountLoginReq} AccountLoginReq
             */
            AccountLoginReq.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.AccountLoginReq)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.AccountLoginReq: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.AccountLoginReq();
                switch (object.login_type) {
                default:
                    if (typeof object.login_type === "number") {
                        message.login_type = object.login_type;
                        break;
                    }
                    break;
                case "LOGIN_TYPE_NONE":
                case 0:
                    message.login_type = 0;
                    break;
                case "LOGIN_TYPE_DEBUG":
                case 1:
                    message.login_type = 1;
                    break;
                }
                if (object.account != null)
                    message.account = String(object.account);
                return message;
            };

            /**
             * Creates a plain object from an AccountLoginReq message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.AccountLoginReq
             * @static
             * @param {simplegoactor.client.AccountLoginReq} message AccountLoginReq
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            AccountLoginReq.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults) {
                    object.login_type = options.enums === String ? "LOGIN_TYPE_NONE" : 0;
                    object.account = "";
                }
                if (message.login_type != null && Object.hasOwnProperty.call(message, "login_type"))
                    object.login_type = options.enums === String ? $root.simplegoactor.client.LoginType[message.login_type] === undefined ? message.login_type : $root.simplegoactor.client.LoginType[message.login_type] : message.login_type;
                if (message.account != null && Object.hasOwnProperty.call(message, "account"))
                    object.account = message.account;
                return object;
            };

            /**
             * Converts this AccountLoginReq to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.AccountLoginReq
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            AccountLoginReq.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for AccountLoginReq
             * @function getTypeUrl
             * @memberof simplegoactor.client.AccountLoginReq
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            AccountLoginReq.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.AccountLoginReq";
            };

            return AccountLoginReq;
        })();

        client.AccountLoginResp = (function() {

            /**
             * Properties of an AccountLoginResp.
             * @memberof simplegoactor.client
             * @interface IAccountLoginResp
             * @property {simplegoactor.client.ErrorCode|null} [code] AccountLoginResp code
             * @property {string|null} [account] AccountLoginResp account
             */

            /**
             * Constructs a new AccountLoginResp.
             * @memberof simplegoactor.client
             * @classdesc Represents an AccountLoginResp.
             * @implements IAccountLoginResp
             * @constructor
             * @param {simplegoactor.client.IAccountLoginResp=} [properties] Properties to set
             */
            function AccountLoginResp(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * AccountLoginResp code.
             * @member {simplegoactor.client.ErrorCode} code
             * @memberof simplegoactor.client.AccountLoginResp
             * @instance
             */
            AccountLoginResp.prototype.code = 0;

            /**
             * AccountLoginResp account.
             * @member {string} account
             * @memberof simplegoactor.client.AccountLoginResp
             * @instance
             */
            AccountLoginResp.prototype.account = "";

            /**
             * Creates a new AccountLoginResp instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.AccountLoginResp
             * @static
             * @param {simplegoactor.client.IAccountLoginResp=} [properties] Properties to set
             * @returns {simplegoactor.client.AccountLoginResp} AccountLoginResp instance
             */
            AccountLoginResp.create = function create(properties) {
                return new AccountLoginResp(properties);
            };

            /**
             * Encodes the specified AccountLoginResp message. Does not implicitly {@link simplegoactor.client.AccountLoginResp.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.AccountLoginResp
             * @static
             * @param {simplegoactor.client.IAccountLoginResp} message AccountLoginResp message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            AccountLoginResp.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int32(message.code);
                if (message.account != null && Object.hasOwnProperty.call(message, "account"))
                    writer.uint32(/* id 2, wireType 2 =*/18).string(message.account);
                return writer;
            };

            /**
             * Encodes the specified AccountLoginResp message, length delimited. Does not implicitly {@link simplegoactor.client.AccountLoginResp.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.AccountLoginResp
             * @static
             * @param {simplegoactor.client.IAccountLoginResp} message AccountLoginResp message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            AccountLoginResp.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes an AccountLoginResp message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.AccountLoginResp
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.AccountLoginResp} AccountLoginResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            AccountLoginResp.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.AccountLoginResp();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.code = reader.int32();
                            break;
                        }
                    case 2: {
                            message.account = reader.string();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes an AccountLoginResp message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.AccountLoginResp
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.AccountLoginResp} AccountLoginResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            AccountLoginResp.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies an AccountLoginResp message.
             * @function verify
             * @memberof simplegoactor.client.AccountLoginResp
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            AccountLoginResp.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    switch (message.code) {
                    default:
                        return "code: enum value expected";
                    case 0:
                    case 1:
                    case 2:
                    case 3:
                    case 4:
                    case 101:
                    case 102:
                    case 103:
                    case 104:
                    case 201:
                    case 202:
                    case 301:
                    case 302:
                    case 303:
                    case 304:
                    case 305:
                    case 306:
                    case 307:
                    case 308:
                    case 309:
                    case 310:
                    case 311:
                        break;
                    }
                if (message.account != null && Object.hasOwnProperty.call(message, "account"))
                    if (!$util.isString(message.account))
                        return "account: string expected";
                return null;
            };

            /**
             * Creates an AccountLoginResp message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.AccountLoginResp
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.AccountLoginResp} AccountLoginResp
             */
            AccountLoginResp.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.AccountLoginResp)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.AccountLoginResp: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.AccountLoginResp();
                switch (object.code) {
                default:
                    if (typeof object.code === "number") {
                        message.code = object.code;
                        break;
                    }
                    break;
                case "ERROR_CODE_OK":
                case 0:
                    message.code = 0;
                    break;
                case "ERROR_CODE_UNKNOWN":
                case 1:
                    message.code = 1;
                    break;
                case "ERROR_CODE_INVALID_PARAM":
                case 2:
                    message.code = 2;
                    break;
                case "ERROR_CODE_NOT_LOGGED_IN":
                case 3:
                    message.code = 3;
                    break;
                case "ERROR_CODE_SERVICE_UNAVAILABLE":
                case 4:
                    message.code = 4;
                    break;
                case "LOGIN_ALREADY_LOGIN":
                case 101:
                    message.code = 101;
                    break;
                case "LOGIN_INVALID_ACCOUNT":
                case 102:
                    message.code = 102;
                    break;
                case "LOGIN_SECTOR_NOT_FOUND":
                case 103:
                    message.code = 103;
                    break;
                case "LOGIN_PLAYER_ALREADY_ONLINE":
                case 104:
                    message.code = 104;
                    break;
                case "DAILY_ALREADY_CLAIMED":
                case 201:
                    message.code = 201;
                    break;
                case "BEANS_NOT_ENOUGH":
                case 202:
                    message.code = 202;
                    break;
                case "GOMOKU_ALREADY_MATCHING":
                case 301:
                    message.code = 301;
                    break;
                case "GOMOKU_NOT_MATCHING":
                case 302:
                    message.code = 302;
                    break;
                case "GOMOKU_ALREADY_IN_ROOM":
                case 303:
                    message.code = 303;
                    break;
                case "GOMOKU_NOT_IN_ROOM":
                case 304:
                    message.code = 304;
                    break;
                case "GOMOKU_ROOM_NOT_FOUND":
                case 305:
                    message.code = 305;
                    break;
                case "GOMOKU_NOT_YOUR_TURN":
                case 306:
                    message.code = 306;
                    break;
                case "GOMOKU_CELL_OCCUPIED":
                case 307:
                    message.code = 307;
                    break;
                case "GOMOKU_GAME_ALREADY_OVER":
                case 308:
                    message.code = 308;
                    break;
                case "GOMOKU_DRAW_ALREADY_PENDING":
                case 309:
                    message.code = 309;
                    break;
                case "GOMOKU_DRAW_NOT_PENDING":
                case 310:
                    message.code = 310;
                    break;
                case "GOMOKU_DRAW_CANNOT_RESPOND_SELF":
                case 311:
                    message.code = 311;
                    break;
                }
                if (object.account != null)
                    message.account = String(object.account);
                return message;
            };

            /**
             * Creates a plain object from an AccountLoginResp message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.AccountLoginResp
             * @static
             * @param {simplegoactor.client.AccountLoginResp} message AccountLoginResp
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            AccountLoginResp.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults) {
                    object.code = options.enums === String ? "ERROR_CODE_OK" : 0;
                    object.account = "";
                }
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    object.code = options.enums === String ? $root.simplegoactor.client.ErrorCode[message.code] === undefined ? message.code : $root.simplegoactor.client.ErrorCode[message.code] : message.code;
                if (message.account != null && Object.hasOwnProperty.call(message, "account"))
                    object.account = message.account;
                return object;
            };

            /**
             * Converts this AccountLoginResp to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.AccountLoginResp
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            AccountLoginResp.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for AccountLoginResp
             * @function getTypeUrl
             * @memberof simplegoactor.client.AccountLoginResp
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            AccountLoginResp.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.AccountLoginResp";
            };

            return AccountLoginResp;
        })();

        client.SectorListReq = (function() {

            /**
             * Properties of a SectorListReq.
             * @memberof simplegoactor.client
             * @interface ISectorListReq
             */

            /**
             * Constructs a new SectorListReq.
             * @memberof simplegoactor.client
             * @classdesc Represents a SectorListReq.
             * @implements ISectorListReq
             * @constructor
             * @param {simplegoactor.client.ISectorListReq=} [properties] Properties to set
             */
            function SectorListReq(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * Creates a new SectorListReq instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.SectorListReq
             * @static
             * @param {simplegoactor.client.ISectorListReq=} [properties] Properties to set
             * @returns {simplegoactor.client.SectorListReq} SectorListReq instance
             */
            SectorListReq.create = function create(properties) {
                return new SectorListReq(properties);
            };

            /**
             * Encodes the specified SectorListReq message. Does not implicitly {@link simplegoactor.client.SectorListReq.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.SectorListReq
             * @static
             * @param {simplegoactor.client.ISectorListReq} message SectorListReq message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            SectorListReq.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                return writer;
            };

            /**
             * Encodes the specified SectorListReq message, length delimited. Does not implicitly {@link simplegoactor.client.SectorListReq.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.SectorListReq
             * @static
             * @param {simplegoactor.client.ISectorListReq} message SectorListReq message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            SectorListReq.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a SectorListReq message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.SectorListReq
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.SectorListReq} SectorListReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            SectorListReq.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.SectorListReq();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a SectorListReq message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.SectorListReq
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.SectorListReq} SectorListReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            SectorListReq.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a SectorListReq message.
             * @function verify
             * @memberof simplegoactor.client.SectorListReq
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            SectorListReq.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                return null;
            };

            /**
             * Creates a SectorListReq message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.SectorListReq
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.SectorListReq} SectorListReq
             */
            SectorListReq.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.SectorListReq)
                    return object;
                return new $root.simplegoactor.client.SectorListReq();
            };

            /**
             * Creates a plain object from a SectorListReq message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.SectorListReq
             * @static
             * @param {simplegoactor.client.SectorListReq} message SectorListReq
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            SectorListReq.toObject = function toObject() {
                return {};
            };

            /**
             * Converts this SectorListReq to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.SectorListReq
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            SectorListReq.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for SectorListReq
             * @function getTypeUrl
             * @memberof simplegoactor.client.SectorListReq
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            SectorListReq.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.SectorListReq";
            };

            return SectorListReq;
        })();

        client.SectorListResp = (function() {

            /**
             * Properties of a SectorListResp.
             * @memberof simplegoactor.client
             * @interface ISectorListResp
             * @property {simplegoactor.client.ErrorCode|null} [code] SectorListResp code
             * @property {Array.<simplegoactor.client.ISectorInfo>|null} [sectors] SectorListResp sectors
             */

            /**
             * Constructs a new SectorListResp.
             * @memberof simplegoactor.client
             * @classdesc Represents a SectorListResp.
             * @implements ISectorListResp
             * @constructor
             * @param {simplegoactor.client.ISectorListResp=} [properties] Properties to set
             */
            function SectorListResp(properties) {
                this.sectors = [];
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * SectorListResp code.
             * @member {simplegoactor.client.ErrorCode} code
             * @memberof simplegoactor.client.SectorListResp
             * @instance
             */
            SectorListResp.prototype.code = 0;

            /**
             * SectorListResp sectors.
             * @member {Array.<simplegoactor.client.ISectorInfo>} sectors
             * @memberof simplegoactor.client.SectorListResp
             * @instance
             */
            SectorListResp.prototype.sectors = $util.emptyArray;

            /**
             * Creates a new SectorListResp instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.SectorListResp
             * @static
             * @param {simplegoactor.client.ISectorListResp=} [properties] Properties to set
             * @returns {simplegoactor.client.SectorListResp} SectorListResp instance
             */
            SectorListResp.create = function create(properties) {
                return new SectorListResp(properties);
            };

            /**
             * Encodes the specified SectorListResp message. Does not implicitly {@link simplegoactor.client.SectorListResp.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.SectorListResp
             * @static
             * @param {simplegoactor.client.ISectorListResp} message SectorListResp message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            SectorListResp.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int32(message.code);
                if (message.sectors != null && message.sectors.length)
                    for (let i = 0; i < message.sectors.length; ++i)
                        $root.simplegoactor.client.SectorInfo.encode(message.sectors[i], writer.uint32(/* id 2, wireType 2 =*/18).fork(), q + 1).ldelim();
                return writer;
            };

            /**
             * Encodes the specified SectorListResp message, length delimited. Does not implicitly {@link simplegoactor.client.SectorListResp.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.SectorListResp
             * @static
             * @param {simplegoactor.client.ISectorListResp} message SectorListResp message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            SectorListResp.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a SectorListResp message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.SectorListResp
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.SectorListResp} SectorListResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            SectorListResp.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.SectorListResp();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.code = reader.int32();
                            break;
                        }
                    case 2: {
                            if (!(message.sectors && message.sectors.length))
                                message.sectors = [];
                            message.sectors.push($root.simplegoactor.client.SectorInfo.decode(reader, reader.uint32(), undefined, long + 1));
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a SectorListResp message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.SectorListResp
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.SectorListResp} SectorListResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            SectorListResp.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a SectorListResp message.
             * @function verify
             * @memberof simplegoactor.client.SectorListResp
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            SectorListResp.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    switch (message.code) {
                    default:
                        return "code: enum value expected";
                    case 0:
                    case 1:
                    case 2:
                    case 3:
                    case 4:
                    case 101:
                    case 102:
                    case 103:
                    case 104:
                    case 201:
                    case 202:
                    case 301:
                    case 302:
                    case 303:
                    case 304:
                    case 305:
                    case 306:
                    case 307:
                    case 308:
                    case 309:
                    case 310:
                    case 311:
                        break;
                    }
                if (message.sectors != null && Object.hasOwnProperty.call(message, "sectors")) {
                    if (!Array.isArray(message.sectors))
                        return "sectors: array expected";
                    for (let i = 0; i < message.sectors.length; ++i) {
                        let error = $root.simplegoactor.client.SectorInfo.verify(message.sectors[i], long + 1);
                        if (error)
                            return "sectors." + error;
                    }
                }
                return null;
            };

            /**
             * Creates a SectorListResp message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.SectorListResp
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.SectorListResp} SectorListResp
             */
            SectorListResp.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.SectorListResp)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.SectorListResp: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.SectorListResp();
                switch (object.code) {
                default:
                    if (typeof object.code === "number") {
                        message.code = object.code;
                        break;
                    }
                    break;
                case "ERROR_CODE_OK":
                case 0:
                    message.code = 0;
                    break;
                case "ERROR_CODE_UNKNOWN":
                case 1:
                    message.code = 1;
                    break;
                case "ERROR_CODE_INVALID_PARAM":
                case 2:
                    message.code = 2;
                    break;
                case "ERROR_CODE_NOT_LOGGED_IN":
                case 3:
                    message.code = 3;
                    break;
                case "ERROR_CODE_SERVICE_UNAVAILABLE":
                case 4:
                    message.code = 4;
                    break;
                case "LOGIN_ALREADY_LOGIN":
                case 101:
                    message.code = 101;
                    break;
                case "LOGIN_INVALID_ACCOUNT":
                case 102:
                    message.code = 102;
                    break;
                case "LOGIN_SECTOR_NOT_FOUND":
                case 103:
                    message.code = 103;
                    break;
                case "LOGIN_PLAYER_ALREADY_ONLINE":
                case 104:
                    message.code = 104;
                    break;
                case "DAILY_ALREADY_CLAIMED":
                case 201:
                    message.code = 201;
                    break;
                case "BEANS_NOT_ENOUGH":
                case 202:
                    message.code = 202;
                    break;
                case "GOMOKU_ALREADY_MATCHING":
                case 301:
                    message.code = 301;
                    break;
                case "GOMOKU_NOT_MATCHING":
                case 302:
                    message.code = 302;
                    break;
                case "GOMOKU_ALREADY_IN_ROOM":
                case 303:
                    message.code = 303;
                    break;
                case "GOMOKU_NOT_IN_ROOM":
                case 304:
                    message.code = 304;
                    break;
                case "GOMOKU_ROOM_NOT_FOUND":
                case 305:
                    message.code = 305;
                    break;
                case "GOMOKU_NOT_YOUR_TURN":
                case 306:
                    message.code = 306;
                    break;
                case "GOMOKU_CELL_OCCUPIED":
                case 307:
                    message.code = 307;
                    break;
                case "GOMOKU_GAME_ALREADY_OVER":
                case 308:
                    message.code = 308;
                    break;
                case "GOMOKU_DRAW_ALREADY_PENDING":
                case 309:
                    message.code = 309;
                    break;
                case "GOMOKU_DRAW_NOT_PENDING":
                case 310:
                    message.code = 310;
                    break;
                case "GOMOKU_DRAW_CANNOT_RESPOND_SELF":
                case 311:
                    message.code = 311;
                    break;
                }
                if (object.sectors) {
                    if (!Array.isArray(object.sectors))
                        throw TypeError(".simplegoactor.client.SectorListResp.sectors: array expected");
                    message.sectors = [];
                    for (let i = 0; i < object.sectors.length; ++i) {
                        if (!$util.isObject(object.sectors[i]))
                            throw TypeError(".simplegoactor.client.SectorListResp.sectors: object expected");
                        message.sectors[i] = $root.simplegoactor.client.SectorInfo.fromObject(object.sectors[i], long + 1);
                    }
                }
                return message;
            };

            /**
             * Creates a plain object from a SectorListResp message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.SectorListResp
             * @static
             * @param {simplegoactor.client.SectorListResp} message SectorListResp
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            SectorListResp.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.arrays || options.defaults)
                    object.sectors = [];
                if (options.defaults)
                    object.code = options.enums === String ? "ERROR_CODE_OK" : 0;
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    object.code = options.enums === String ? $root.simplegoactor.client.ErrorCode[message.code] === undefined ? message.code : $root.simplegoactor.client.ErrorCode[message.code] : message.code;
                if (message.sectors && message.sectors.length) {
                    object.sectors = [];
                    for (let j = 0; j < message.sectors.length; ++j)
                        object.sectors[j] = $root.simplegoactor.client.SectorInfo.toObject(message.sectors[j], options, q + 1);
                }
                return object;
            };

            /**
             * Converts this SectorListResp to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.SectorListResp
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            SectorListResp.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for SectorListResp
             * @function getTypeUrl
             * @memberof simplegoactor.client.SectorListResp
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            SectorListResp.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.SectorListResp";
            };

            return SectorListResp;
        })();

        client.PlayerLoginReq = (function() {

            /**
             * Properties of a PlayerLoginReq.
             * @memberof simplegoactor.client
             * @interface IPlayerLoginReq
             * @property {number|null} [sector_id] PlayerLoginReq sector_id
             */

            /**
             * Constructs a new PlayerLoginReq.
             * @memberof simplegoactor.client
             * @classdesc Represents a PlayerLoginReq.
             * @implements IPlayerLoginReq
             * @constructor
             * @param {simplegoactor.client.IPlayerLoginReq=} [properties] Properties to set
             */
            function PlayerLoginReq(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * PlayerLoginReq sector_id.
             * @member {number} sector_id
             * @memberof simplegoactor.client.PlayerLoginReq
             * @instance
             */
            PlayerLoginReq.prototype.sector_id = 0;

            /**
             * Creates a new PlayerLoginReq instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.PlayerLoginReq
             * @static
             * @param {simplegoactor.client.IPlayerLoginReq=} [properties] Properties to set
             * @returns {simplegoactor.client.PlayerLoginReq} PlayerLoginReq instance
             */
            PlayerLoginReq.create = function create(properties) {
                return new PlayerLoginReq(properties);
            };

            /**
             * Encodes the specified PlayerLoginReq message. Does not implicitly {@link simplegoactor.client.PlayerLoginReq.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.PlayerLoginReq
             * @static
             * @param {simplegoactor.client.IPlayerLoginReq} message PlayerLoginReq message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            PlayerLoginReq.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.sector_id != null && Object.hasOwnProperty.call(message, "sector_id"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int32(message.sector_id);
                return writer;
            };

            /**
             * Encodes the specified PlayerLoginReq message, length delimited. Does not implicitly {@link simplegoactor.client.PlayerLoginReq.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.PlayerLoginReq
             * @static
             * @param {simplegoactor.client.IPlayerLoginReq} message PlayerLoginReq message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            PlayerLoginReq.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a PlayerLoginReq message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.PlayerLoginReq
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.PlayerLoginReq} PlayerLoginReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            PlayerLoginReq.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.PlayerLoginReq();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.sector_id = reader.int32();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a PlayerLoginReq message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.PlayerLoginReq
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.PlayerLoginReq} PlayerLoginReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            PlayerLoginReq.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a PlayerLoginReq message.
             * @function verify
             * @memberof simplegoactor.client.PlayerLoginReq
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            PlayerLoginReq.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.sector_id != null && Object.hasOwnProperty.call(message, "sector_id"))
                    if (!$util.isInteger(message.sector_id))
                        return "sector_id: integer expected";
                return null;
            };

            /**
             * Creates a PlayerLoginReq message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.PlayerLoginReq
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.PlayerLoginReq} PlayerLoginReq
             */
            PlayerLoginReq.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.PlayerLoginReq)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.PlayerLoginReq: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.PlayerLoginReq();
                if (object.sector_id != null)
                    message.sector_id = object.sector_id | 0;
                return message;
            };

            /**
             * Creates a plain object from a PlayerLoginReq message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.PlayerLoginReq
             * @static
             * @param {simplegoactor.client.PlayerLoginReq} message PlayerLoginReq
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            PlayerLoginReq.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults)
                    object.sector_id = 0;
                if (message.sector_id != null && Object.hasOwnProperty.call(message, "sector_id"))
                    object.sector_id = message.sector_id;
                return object;
            };

            /**
             * Converts this PlayerLoginReq to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.PlayerLoginReq
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            PlayerLoginReq.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for PlayerLoginReq
             * @function getTypeUrl
             * @memberof simplegoactor.client.PlayerLoginReq
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            PlayerLoginReq.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.PlayerLoginReq";
            };

            return PlayerLoginReq;
        })();

        client.PlayerLoginResp = (function() {

            /**
             * Properties of a PlayerLoginResp.
             * @memberof simplegoactor.client
             * @interface IPlayerLoginResp
             * @property {simplegoactor.client.ErrorCode|null} [code] PlayerLoginResp code
             * @property {number|Long|null} [player_id] PlayerLoginResp player_id
             */

            /**
             * Constructs a new PlayerLoginResp.
             * @memberof simplegoactor.client
             * @classdesc Represents a PlayerLoginResp.
             * @implements IPlayerLoginResp
             * @constructor
             * @param {simplegoactor.client.IPlayerLoginResp=} [properties] Properties to set
             */
            function PlayerLoginResp(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * PlayerLoginResp code.
             * @member {simplegoactor.client.ErrorCode} code
             * @memberof simplegoactor.client.PlayerLoginResp
             * @instance
             */
            PlayerLoginResp.prototype.code = 0;

            /**
             * PlayerLoginResp player_id.
             * @member {number|Long} player_id
             * @memberof simplegoactor.client.PlayerLoginResp
             * @instance
             */
            PlayerLoginResp.prototype.player_id = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * Creates a new PlayerLoginResp instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.PlayerLoginResp
             * @static
             * @param {simplegoactor.client.IPlayerLoginResp=} [properties] Properties to set
             * @returns {simplegoactor.client.PlayerLoginResp} PlayerLoginResp instance
             */
            PlayerLoginResp.create = function create(properties) {
                return new PlayerLoginResp(properties);
            };

            /**
             * Encodes the specified PlayerLoginResp message. Does not implicitly {@link simplegoactor.client.PlayerLoginResp.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.PlayerLoginResp
             * @static
             * @param {simplegoactor.client.IPlayerLoginResp} message PlayerLoginResp message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            PlayerLoginResp.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int32(message.code);
                if (message.player_id != null && Object.hasOwnProperty.call(message, "player_id"))
                    writer.uint32(/* id 2, wireType 0 =*/16).int64(message.player_id);
                return writer;
            };

            /**
             * Encodes the specified PlayerLoginResp message, length delimited. Does not implicitly {@link simplegoactor.client.PlayerLoginResp.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.PlayerLoginResp
             * @static
             * @param {simplegoactor.client.IPlayerLoginResp} message PlayerLoginResp message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            PlayerLoginResp.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a PlayerLoginResp message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.PlayerLoginResp
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.PlayerLoginResp} PlayerLoginResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            PlayerLoginResp.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.PlayerLoginResp();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.code = reader.int32();
                            break;
                        }
                    case 2: {
                            message.player_id = reader.int64();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a PlayerLoginResp message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.PlayerLoginResp
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.PlayerLoginResp} PlayerLoginResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            PlayerLoginResp.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a PlayerLoginResp message.
             * @function verify
             * @memberof simplegoactor.client.PlayerLoginResp
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            PlayerLoginResp.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    switch (message.code) {
                    default:
                        return "code: enum value expected";
                    case 0:
                    case 1:
                    case 2:
                    case 3:
                    case 4:
                    case 101:
                    case 102:
                    case 103:
                    case 104:
                    case 201:
                    case 202:
                    case 301:
                    case 302:
                    case 303:
                    case 304:
                    case 305:
                    case 306:
                    case 307:
                    case 308:
                    case 309:
                    case 310:
                    case 311:
                        break;
                    }
                if (message.player_id != null && Object.hasOwnProperty.call(message, "player_id"))
                    if (!$util.isInteger(message.player_id) && !(message.player_id && $util.isInteger(message.player_id.low) && $util.isInteger(message.player_id.high)))
                        return "player_id: integer|Long expected";
                return null;
            };

            /**
             * Creates a PlayerLoginResp message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.PlayerLoginResp
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.PlayerLoginResp} PlayerLoginResp
             */
            PlayerLoginResp.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.PlayerLoginResp)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.PlayerLoginResp: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.PlayerLoginResp();
                switch (object.code) {
                default:
                    if (typeof object.code === "number") {
                        message.code = object.code;
                        break;
                    }
                    break;
                case "ERROR_CODE_OK":
                case 0:
                    message.code = 0;
                    break;
                case "ERROR_CODE_UNKNOWN":
                case 1:
                    message.code = 1;
                    break;
                case "ERROR_CODE_INVALID_PARAM":
                case 2:
                    message.code = 2;
                    break;
                case "ERROR_CODE_NOT_LOGGED_IN":
                case 3:
                    message.code = 3;
                    break;
                case "ERROR_CODE_SERVICE_UNAVAILABLE":
                case 4:
                    message.code = 4;
                    break;
                case "LOGIN_ALREADY_LOGIN":
                case 101:
                    message.code = 101;
                    break;
                case "LOGIN_INVALID_ACCOUNT":
                case 102:
                    message.code = 102;
                    break;
                case "LOGIN_SECTOR_NOT_FOUND":
                case 103:
                    message.code = 103;
                    break;
                case "LOGIN_PLAYER_ALREADY_ONLINE":
                case 104:
                    message.code = 104;
                    break;
                case "DAILY_ALREADY_CLAIMED":
                case 201:
                    message.code = 201;
                    break;
                case "BEANS_NOT_ENOUGH":
                case 202:
                    message.code = 202;
                    break;
                case "GOMOKU_ALREADY_MATCHING":
                case 301:
                    message.code = 301;
                    break;
                case "GOMOKU_NOT_MATCHING":
                case 302:
                    message.code = 302;
                    break;
                case "GOMOKU_ALREADY_IN_ROOM":
                case 303:
                    message.code = 303;
                    break;
                case "GOMOKU_NOT_IN_ROOM":
                case 304:
                    message.code = 304;
                    break;
                case "GOMOKU_ROOM_NOT_FOUND":
                case 305:
                    message.code = 305;
                    break;
                case "GOMOKU_NOT_YOUR_TURN":
                case 306:
                    message.code = 306;
                    break;
                case "GOMOKU_CELL_OCCUPIED":
                case 307:
                    message.code = 307;
                    break;
                case "GOMOKU_GAME_ALREADY_OVER":
                case 308:
                    message.code = 308;
                    break;
                case "GOMOKU_DRAW_ALREADY_PENDING":
                case 309:
                    message.code = 309;
                    break;
                case "GOMOKU_DRAW_NOT_PENDING":
                case 310:
                    message.code = 310;
                    break;
                case "GOMOKU_DRAW_CANNOT_RESPOND_SELF":
                case 311:
                    message.code = 311;
                    break;
                }
                if (object.player_id != null)
                    if ($util.Long)
                        message.player_id = $util.Long.fromValue(object.player_id, false);
                    else if (typeof object.player_id === "string")
                        message.player_id = parseInt(object.player_id, 10);
                    else if (typeof object.player_id === "number")
                        message.player_id = object.player_id;
                    else if (typeof object.player_id === "object")
                        message.player_id = new $util.LongBits(object.player_id.low >>> 0, object.player_id.high >>> 0).toNumber();
                return message;
            };

            /**
             * Creates a plain object from a PlayerLoginResp message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.PlayerLoginResp
             * @static
             * @param {simplegoactor.client.PlayerLoginResp} message PlayerLoginResp
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            PlayerLoginResp.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults) {
                    object.code = options.enums === String ? "ERROR_CODE_OK" : 0;
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.player_id = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.player_id = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                }
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    object.code = options.enums === String ? $root.simplegoactor.client.ErrorCode[message.code] === undefined ? message.code : $root.simplegoactor.client.ErrorCode[message.code] : message.code;
                if (message.player_id != null && Object.hasOwnProperty.call(message, "player_id"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.player_id = typeof message.player_id === "number" ? BigInt(message.player_id) : $util.Long.fromBits(message.player_id.low >>> 0, message.player_id.high >>> 0, false).toBigInt();
                    else if (typeof message.player_id === "number")
                        object.player_id = options.longs === String ? String(message.player_id) : message.player_id;
                    else
                        object.player_id = options.longs === String ? $util.Long.prototype.toString.call(message.player_id) : options.longs === Number ? new $util.LongBits(message.player_id.low >>> 0, message.player_id.high >>> 0).toNumber() : message.player_id;
                return object;
            };

            /**
             * Converts this PlayerLoginResp to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.PlayerLoginResp
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            PlayerLoginResp.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for PlayerLoginResp
             * @function getTypeUrl
             * @memberof simplegoactor.client.PlayerLoginResp
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            PlayerLoginResp.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.PlayerLoginResp";
            };

            return PlayerLoginResp;
        })();

        client.DailyClaimReq = (function() {

            /**
             * Properties of a DailyClaimReq.
             * @memberof simplegoactor.client
             * @interface IDailyClaimReq
             */

            /**
             * Constructs a new DailyClaimReq.
             * @memberof simplegoactor.client
             * @classdesc Represents a DailyClaimReq.
             * @implements IDailyClaimReq
             * @constructor
             * @param {simplegoactor.client.IDailyClaimReq=} [properties] Properties to set
             */
            function DailyClaimReq(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * Creates a new DailyClaimReq instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.DailyClaimReq
             * @static
             * @param {simplegoactor.client.IDailyClaimReq=} [properties] Properties to set
             * @returns {simplegoactor.client.DailyClaimReq} DailyClaimReq instance
             */
            DailyClaimReq.create = function create(properties) {
                return new DailyClaimReq(properties);
            };

            /**
             * Encodes the specified DailyClaimReq message. Does not implicitly {@link simplegoactor.client.DailyClaimReq.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.DailyClaimReq
             * @static
             * @param {simplegoactor.client.IDailyClaimReq} message DailyClaimReq message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            DailyClaimReq.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                return writer;
            };

            /**
             * Encodes the specified DailyClaimReq message, length delimited. Does not implicitly {@link simplegoactor.client.DailyClaimReq.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.DailyClaimReq
             * @static
             * @param {simplegoactor.client.IDailyClaimReq} message DailyClaimReq message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            DailyClaimReq.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a DailyClaimReq message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.DailyClaimReq
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.DailyClaimReq} DailyClaimReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            DailyClaimReq.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.DailyClaimReq();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a DailyClaimReq message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.DailyClaimReq
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.DailyClaimReq} DailyClaimReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            DailyClaimReq.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a DailyClaimReq message.
             * @function verify
             * @memberof simplegoactor.client.DailyClaimReq
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            DailyClaimReq.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                return null;
            };

            /**
             * Creates a DailyClaimReq message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.DailyClaimReq
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.DailyClaimReq} DailyClaimReq
             */
            DailyClaimReq.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.DailyClaimReq)
                    return object;
                return new $root.simplegoactor.client.DailyClaimReq();
            };

            /**
             * Creates a plain object from a DailyClaimReq message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.DailyClaimReq
             * @static
             * @param {simplegoactor.client.DailyClaimReq} message DailyClaimReq
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            DailyClaimReq.toObject = function toObject() {
                return {};
            };

            /**
             * Converts this DailyClaimReq to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.DailyClaimReq
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            DailyClaimReq.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for DailyClaimReq
             * @function getTypeUrl
             * @memberof simplegoactor.client.DailyClaimReq
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            DailyClaimReq.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.DailyClaimReq";
            };

            return DailyClaimReq;
        })();

        client.DailyClaimResp = (function() {

            /**
             * Properties of a DailyClaimResp.
             * @memberof simplegoactor.client
             * @interface IDailyClaimResp
             * @property {simplegoactor.client.ErrorCode|null} [code] DailyClaimResp code
             * @property {number|Long|null} [claim_beans] DailyClaimResp claim_beans
             * @property {number|Long|null} [total_beans] DailyClaimResp total_beans
             * @property {string|null} [claim_day] DailyClaimResp claim_day
             */

            /**
             * Constructs a new DailyClaimResp.
             * @memberof simplegoactor.client
             * @classdesc Represents a DailyClaimResp.
             * @implements IDailyClaimResp
             * @constructor
             * @param {simplegoactor.client.IDailyClaimResp=} [properties] Properties to set
             */
            function DailyClaimResp(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * DailyClaimResp code.
             * @member {simplegoactor.client.ErrorCode} code
             * @memberof simplegoactor.client.DailyClaimResp
             * @instance
             */
            DailyClaimResp.prototype.code = 0;

            /**
             * DailyClaimResp claim_beans.
             * @member {number|Long} claim_beans
             * @memberof simplegoactor.client.DailyClaimResp
             * @instance
             */
            DailyClaimResp.prototype.claim_beans = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * DailyClaimResp total_beans.
             * @member {number|Long} total_beans
             * @memberof simplegoactor.client.DailyClaimResp
             * @instance
             */
            DailyClaimResp.prototype.total_beans = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * DailyClaimResp claim_day.
             * @member {string} claim_day
             * @memberof simplegoactor.client.DailyClaimResp
             * @instance
             */
            DailyClaimResp.prototype.claim_day = "";

            /**
             * Creates a new DailyClaimResp instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.DailyClaimResp
             * @static
             * @param {simplegoactor.client.IDailyClaimResp=} [properties] Properties to set
             * @returns {simplegoactor.client.DailyClaimResp} DailyClaimResp instance
             */
            DailyClaimResp.create = function create(properties) {
                return new DailyClaimResp(properties);
            };

            /**
             * Encodes the specified DailyClaimResp message. Does not implicitly {@link simplegoactor.client.DailyClaimResp.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.DailyClaimResp
             * @static
             * @param {simplegoactor.client.IDailyClaimResp} message DailyClaimResp message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            DailyClaimResp.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int32(message.code);
                if (message.claim_beans != null && Object.hasOwnProperty.call(message, "claim_beans"))
                    writer.uint32(/* id 2, wireType 0 =*/16).int64(message.claim_beans);
                if (message.total_beans != null && Object.hasOwnProperty.call(message, "total_beans"))
                    writer.uint32(/* id 3, wireType 0 =*/24).int64(message.total_beans);
                if (message.claim_day != null && Object.hasOwnProperty.call(message, "claim_day"))
                    writer.uint32(/* id 4, wireType 2 =*/34).string(message.claim_day);
                return writer;
            };

            /**
             * Encodes the specified DailyClaimResp message, length delimited. Does not implicitly {@link simplegoactor.client.DailyClaimResp.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.DailyClaimResp
             * @static
             * @param {simplegoactor.client.IDailyClaimResp} message DailyClaimResp message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            DailyClaimResp.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a DailyClaimResp message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.DailyClaimResp
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.DailyClaimResp} DailyClaimResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            DailyClaimResp.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.DailyClaimResp();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.code = reader.int32();
                            break;
                        }
                    case 2: {
                            message.claim_beans = reader.int64();
                            break;
                        }
                    case 3: {
                            message.total_beans = reader.int64();
                            break;
                        }
                    case 4: {
                            message.claim_day = reader.string();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a DailyClaimResp message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.DailyClaimResp
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.DailyClaimResp} DailyClaimResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            DailyClaimResp.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a DailyClaimResp message.
             * @function verify
             * @memberof simplegoactor.client.DailyClaimResp
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            DailyClaimResp.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    switch (message.code) {
                    default:
                        return "code: enum value expected";
                    case 0:
                    case 1:
                    case 2:
                    case 3:
                    case 4:
                    case 101:
                    case 102:
                    case 103:
                    case 104:
                    case 201:
                    case 202:
                    case 301:
                    case 302:
                    case 303:
                    case 304:
                    case 305:
                    case 306:
                    case 307:
                    case 308:
                    case 309:
                    case 310:
                    case 311:
                        break;
                    }
                if (message.claim_beans != null && Object.hasOwnProperty.call(message, "claim_beans"))
                    if (!$util.isInteger(message.claim_beans) && !(message.claim_beans && $util.isInteger(message.claim_beans.low) && $util.isInteger(message.claim_beans.high)))
                        return "claim_beans: integer|Long expected";
                if (message.total_beans != null && Object.hasOwnProperty.call(message, "total_beans"))
                    if (!$util.isInteger(message.total_beans) && !(message.total_beans && $util.isInteger(message.total_beans.low) && $util.isInteger(message.total_beans.high)))
                        return "total_beans: integer|Long expected";
                if (message.claim_day != null && Object.hasOwnProperty.call(message, "claim_day"))
                    if (!$util.isString(message.claim_day))
                        return "claim_day: string expected";
                return null;
            };

            /**
             * Creates a DailyClaimResp message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.DailyClaimResp
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.DailyClaimResp} DailyClaimResp
             */
            DailyClaimResp.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.DailyClaimResp)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.DailyClaimResp: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.DailyClaimResp();
                switch (object.code) {
                default:
                    if (typeof object.code === "number") {
                        message.code = object.code;
                        break;
                    }
                    break;
                case "ERROR_CODE_OK":
                case 0:
                    message.code = 0;
                    break;
                case "ERROR_CODE_UNKNOWN":
                case 1:
                    message.code = 1;
                    break;
                case "ERROR_CODE_INVALID_PARAM":
                case 2:
                    message.code = 2;
                    break;
                case "ERROR_CODE_NOT_LOGGED_IN":
                case 3:
                    message.code = 3;
                    break;
                case "ERROR_CODE_SERVICE_UNAVAILABLE":
                case 4:
                    message.code = 4;
                    break;
                case "LOGIN_ALREADY_LOGIN":
                case 101:
                    message.code = 101;
                    break;
                case "LOGIN_INVALID_ACCOUNT":
                case 102:
                    message.code = 102;
                    break;
                case "LOGIN_SECTOR_NOT_FOUND":
                case 103:
                    message.code = 103;
                    break;
                case "LOGIN_PLAYER_ALREADY_ONLINE":
                case 104:
                    message.code = 104;
                    break;
                case "DAILY_ALREADY_CLAIMED":
                case 201:
                    message.code = 201;
                    break;
                case "BEANS_NOT_ENOUGH":
                case 202:
                    message.code = 202;
                    break;
                case "GOMOKU_ALREADY_MATCHING":
                case 301:
                    message.code = 301;
                    break;
                case "GOMOKU_NOT_MATCHING":
                case 302:
                    message.code = 302;
                    break;
                case "GOMOKU_ALREADY_IN_ROOM":
                case 303:
                    message.code = 303;
                    break;
                case "GOMOKU_NOT_IN_ROOM":
                case 304:
                    message.code = 304;
                    break;
                case "GOMOKU_ROOM_NOT_FOUND":
                case 305:
                    message.code = 305;
                    break;
                case "GOMOKU_NOT_YOUR_TURN":
                case 306:
                    message.code = 306;
                    break;
                case "GOMOKU_CELL_OCCUPIED":
                case 307:
                    message.code = 307;
                    break;
                case "GOMOKU_GAME_ALREADY_OVER":
                case 308:
                    message.code = 308;
                    break;
                case "GOMOKU_DRAW_ALREADY_PENDING":
                case 309:
                    message.code = 309;
                    break;
                case "GOMOKU_DRAW_NOT_PENDING":
                case 310:
                    message.code = 310;
                    break;
                case "GOMOKU_DRAW_CANNOT_RESPOND_SELF":
                case 311:
                    message.code = 311;
                    break;
                }
                if (object.claim_beans != null)
                    if ($util.Long)
                        message.claim_beans = $util.Long.fromValue(object.claim_beans, false);
                    else if (typeof object.claim_beans === "string")
                        message.claim_beans = parseInt(object.claim_beans, 10);
                    else if (typeof object.claim_beans === "number")
                        message.claim_beans = object.claim_beans;
                    else if (typeof object.claim_beans === "object")
                        message.claim_beans = new $util.LongBits(object.claim_beans.low >>> 0, object.claim_beans.high >>> 0).toNumber();
                if (object.total_beans != null)
                    if ($util.Long)
                        message.total_beans = $util.Long.fromValue(object.total_beans, false);
                    else if (typeof object.total_beans === "string")
                        message.total_beans = parseInt(object.total_beans, 10);
                    else if (typeof object.total_beans === "number")
                        message.total_beans = object.total_beans;
                    else if (typeof object.total_beans === "object")
                        message.total_beans = new $util.LongBits(object.total_beans.low >>> 0, object.total_beans.high >>> 0).toNumber();
                if (object.claim_day != null)
                    message.claim_day = String(object.claim_day);
                return message;
            };

            /**
             * Creates a plain object from a DailyClaimResp message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.DailyClaimResp
             * @static
             * @param {simplegoactor.client.DailyClaimResp} message DailyClaimResp
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            DailyClaimResp.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults) {
                    object.code = options.enums === String ? "ERROR_CODE_OK" : 0;
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.claim_beans = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.claim_beans = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.total_beans = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.total_beans = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                    object.claim_day = "";
                }
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    object.code = options.enums === String ? $root.simplegoactor.client.ErrorCode[message.code] === undefined ? message.code : $root.simplegoactor.client.ErrorCode[message.code] : message.code;
                if (message.claim_beans != null && Object.hasOwnProperty.call(message, "claim_beans"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.claim_beans = typeof message.claim_beans === "number" ? BigInt(message.claim_beans) : $util.Long.fromBits(message.claim_beans.low >>> 0, message.claim_beans.high >>> 0, false).toBigInt();
                    else if (typeof message.claim_beans === "number")
                        object.claim_beans = options.longs === String ? String(message.claim_beans) : message.claim_beans;
                    else
                        object.claim_beans = options.longs === String ? $util.Long.prototype.toString.call(message.claim_beans) : options.longs === Number ? new $util.LongBits(message.claim_beans.low >>> 0, message.claim_beans.high >>> 0).toNumber() : message.claim_beans;
                if (message.total_beans != null && Object.hasOwnProperty.call(message, "total_beans"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.total_beans = typeof message.total_beans === "number" ? BigInt(message.total_beans) : $util.Long.fromBits(message.total_beans.low >>> 0, message.total_beans.high >>> 0, false).toBigInt();
                    else if (typeof message.total_beans === "number")
                        object.total_beans = options.longs === String ? String(message.total_beans) : message.total_beans;
                    else
                        object.total_beans = options.longs === String ? $util.Long.prototype.toString.call(message.total_beans) : options.longs === Number ? new $util.LongBits(message.total_beans.low >>> 0, message.total_beans.high >>> 0).toNumber() : message.total_beans;
                if (message.claim_day != null && Object.hasOwnProperty.call(message, "claim_day"))
                    object.claim_day = message.claim_day;
                return object;
            };

            /**
             * Converts this DailyClaimResp to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.DailyClaimResp
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            DailyClaimResp.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for DailyClaimResp
             * @function getTypeUrl
             * @memberof simplegoactor.client.DailyClaimResp
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            DailyClaimResp.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.DailyClaimResp";
            };

            return DailyClaimResp;
        })();

        client.AccountLogoutPush = (function() {

            /**
             * Properties of an AccountLogoutPush.
             * @memberof simplegoactor.client
             * @interface IAccountLogoutPush
             * @property {simplegoactor.client.LogoutReason|null} [reason] AccountLogoutPush reason
             * @property {string|null} [message] AccountLogoutPush message
             */

            /**
             * Constructs a new AccountLogoutPush.
             * @memberof simplegoactor.client
             * @classdesc Represents an AccountLogoutPush.
             * @implements IAccountLogoutPush
             * @constructor
             * @param {simplegoactor.client.IAccountLogoutPush=} [properties] Properties to set
             */
            function AccountLogoutPush(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * AccountLogoutPush reason.
             * @member {simplegoactor.client.LogoutReason} reason
             * @memberof simplegoactor.client.AccountLogoutPush
             * @instance
             */
            AccountLogoutPush.prototype.reason = 0;

            /**
             * AccountLogoutPush message.
             * @member {string} message
             * @memberof simplegoactor.client.AccountLogoutPush
             * @instance
             */
            AccountLogoutPush.prototype.message = "";

            /**
             * Creates a new AccountLogoutPush instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.AccountLogoutPush
             * @static
             * @param {simplegoactor.client.IAccountLogoutPush=} [properties] Properties to set
             * @returns {simplegoactor.client.AccountLogoutPush} AccountLogoutPush instance
             */
            AccountLogoutPush.create = function create(properties) {
                return new AccountLogoutPush(properties);
            };

            /**
             * Encodes the specified AccountLogoutPush message. Does not implicitly {@link simplegoactor.client.AccountLogoutPush.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.AccountLogoutPush
             * @static
             * @param {simplegoactor.client.IAccountLogoutPush} message AccountLogoutPush message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            AccountLogoutPush.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.reason != null && Object.hasOwnProperty.call(message, "reason"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int32(message.reason);
                if (message.message != null && Object.hasOwnProperty.call(message, "message"))
                    writer.uint32(/* id 2, wireType 2 =*/18).string(message.message);
                return writer;
            };

            /**
             * Encodes the specified AccountLogoutPush message, length delimited. Does not implicitly {@link simplegoactor.client.AccountLogoutPush.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.AccountLogoutPush
             * @static
             * @param {simplegoactor.client.IAccountLogoutPush} message AccountLogoutPush message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            AccountLogoutPush.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes an AccountLogoutPush message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.AccountLogoutPush
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.AccountLogoutPush} AccountLogoutPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            AccountLogoutPush.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.AccountLogoutPush();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.reason = reader.int32();
                            break;
                        }
                    case 2: {
                            message.message = reader.string();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes an AccountLogoutPush message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.AccountLogoutPush
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.AccountLogoutPush} AccountLogoutPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            AccountLogoutPush.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies an AccountLogoutPush message.
             * @function verify
             * @memberof simplegoactor.client.AccountLogoutPush
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            AccountLogoutPush.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.reason != null && Object.hasOwnProperty.call(message, "reason"))
                    switch (message.reason) {
                    default:
                        return "reason: enum value expected";
                    case 0:
                    case 1:
                    case 2:
                    case 3:
                        break;
                    }
                if (message.message != null && Object.hasOwnProperty.call(message, "message"))
                    if (!$util.isString(message.message))
                        return "message: string expected";
                return null;
            };

            /**
             * Creates an AccountLogoutPush message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.AccountLogoutPush
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.AccountLogoutPush} AccountLogoutPush
             */
            AccountLogoutPush.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.AccountLogoutPush)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.AccountLogoutPush: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.AccountLogoutPush();
                switch (object.reason) {
                default:
                    if (typeof object.reason === "number") {
                        message.reason = object.reason;
                        break;
                    }
                    break;
                case "LOGOUT_REASON_NONE":
                case 0:
                    message.reason = 0;
                    break;
                case "LOGOUT_OTHER_LOGIN":
                case 1:
                    message.reason = 1;
                    break;
                case "LOGOUT_SERVER_SHUTDOWN":
                case 2:
                    message.reason = 2;
                    break;
                case "LOGOUT_HEARTBEAT_TIMEOUT":
                case 3:
                    message.reason = 3;
                    break;
                }
                if (object.message != null)
                    message.message = String(object.message);
                return message;
            };

            /**
             * Creates a plain object from an AccountLogoutPush message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.AccountLogoutPush
             * @static
             * @param {simplegoactor.client.AccountLogoutPush} message AccountLogoutPush
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            AccountLogoutPush.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults) {
                    object.reason = options.enums === String ? "LOGOUT_REASON_NONE" : 0;
                    object.message = "";
                }
                if (message.reason != null && Object.hasOwnProperty.call(message, "reason"))
                    object.reason = options.enums === String ? $root.simplegoactor.client.LogoutReason[message.reason] === undefined ? message.reason : $root.simplegoactor.client.LogoutReason[message.reason] : message.reason;
                if (message.message != null && Object.hasOwnProperty.call(message, "message"))
                    object.message = message.message;
                return object;
            };

            /**
             * Converts this AccountLogoutPush to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.AccountLogoutPush
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            AccountLogoutPush.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for AccountLogoutPush
             * @function getTypeUrl
             * @memberof simplegoactor.client.AccountLogoutPush
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            AccountLogoutPush.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.AccountLogoutPush";
            };

            return AccountLogoutPush;
        })();

        client.AccountFailPush = (function() {

            /**
             * Properties of an AccountFailPush.
             * @memberof simplegoactor.client
             * @interface IAccountFailPush
             * @property {simplegoactor.client.ErrorCode|null} [code] AccountFailPush code
             * @property {string|null} [message] AccountFailPush message
             */

            /**
             * Constructs a new AccountFailPush.
             * @memberof simplegoactor.client
             * @classdesc Represents an AccountFailPush.
             * @implements IAccountFailPush
             * @constructor
             * @param {simplegoactor.client.IAccountFailPush=} [properties] Properties to set
             */
            function AccountFailPush(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * AccountFailPush code.
             * @member {simplegoactor.client.ErrorCode} code
             * @memberof simplegoactor.client.AccountFailPush
             * @instance
             */
            AccountFailPush.prototype.code = 0;

            /**
             * AccountFailPush message.
             * @member {string} message
             * @memberof simplegoactor.client.AccountFailPush
             * @instance
             */
            AccountFailPush.prototype.message = "";

            /**
             * Creates a new AccountFailPush instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.AccountFailPush
             * @static
             * @param {simplegoactor.client.IAccountFailPush=} [properties] Properties to set
             * @returns {simplegoactor.client.AccountFailPush} AccountFailPush instance
             */
            AccountFailPush.create = function create(properties) {
                return new AccountFailPush(properties);
            };

            /**
             * Encodes the specified AccountFailPush message. Does not implicitly {@link simplegoactor.client.AccountFailPush.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.AccountFailPush
             * @static
             * @param {simplegoactor.client.IAccountFailPush} message AccountFailPush message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            AccountFailPush.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int32(message.code);
                if (message.message != null && Object.hasOwnProperty.call(message, "message"))
                    writer.uint32(/* id 2, wireType 2 =*/18).string(message.message);
                return writer;
            };

            /**
             * Encodes the specified AccountFailPush message, length delimited. Does not implicitly {@link simplegoactor.client.AccountFailPush.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.AccountFailPush
             * @static
             * @param {simplegoactor.client.IAccountFailPush} message AccountFailPush message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            AccountFailPush.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes an AccountFailPush message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.AccountFailPush
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.AccountFailPush} AccountFailPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            AccountFailPush.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.AccountFailPush();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.code = reader.int32();
                            break;
                        }
                    case 2: {
                            message.message = reader.string();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes an AccountFailPush message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.AccountFailPush
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.AccountFailPush} AccountFailPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            AccountFailPush.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies an AccountFailPush message.
             * @function verify
             * @memberof simplegoactor.client.AccountFailPush
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            AccountFailPush.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    switch (message.code) {
                    default:
                        return "code: enum value expected";
                    case 0:
                    case 1:
                    case 2:
                    case 3:
                    case 4:
                    case 101:
                    case 102:
                    case 103:
                    case 104:
                    case 201:
                    case 202:
                    case 301:
                    case 302:
                    case 303:
                    case 304:
                    case 305:
                    case 306:
                    case 307:
                    case 308:
                    case 309:
                    case 310:
                    case 311:
                        break;
                    }
                if (message.message != null && Object.hasOwnProperty.call(message, "message"))
                    if (!$util.isString(message.message))
                        return "message: string expected";
                return null;
            };

            /**
             * Creates an AccountFailPush message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.AccountFailPush
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.AccountFailPush} AccountFailPush
             */
            AccountFailPush.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.AccountFailPush)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.AccountFailPush: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.AccountFailPush();
                switch (object.code) {
                default:
                    if (typeof object.code === "number") {
                        message.code = object.code;
                        break;
                    }
                    break;
                case "ERROR_CODE_OK":
                case 0:
                    message.code = 0;
                    break;
                case "ERROR_CODE_UNKNOWN":
                case 1:
                    message.code = 1;
                    break;
                case "ERROR_CODE_INVALID_PARAM":
                case 2:
                    message.code = 2;
                    break;
                case "ERROR_CODE_NOT_LOGGED_IN":
                case 3:
                    message.code = 3;
                    break;
                case "ERROR_CODE_SERVICE_UNAVAILABLE":
                case 4:
                    message.code = 4;
                    break;
                case "LOGIN_ALREADY_LOGIN":
                case 101:
                    message.code = 101;
                    break;
                case "LOGIN_INVALID_ACCOUNT":
                case 102:
                    message.code = 102;
                    break;
                case "LOGIN_SECTOR_NOT_FOUND":
                case 103:
                    message.code = 103;
                    break;
                case "LOGIN_PLAYER_ALREADY_ONLINE":
                case 104:
                    message.code = 104;
                    break;
                case "DAILY_ALREADY_CLAIMED":
                case 201:
                    message.code = 201;
                    break;
                case "BEANS_NOT_ENOUGH":
                case 202:
                    message.code = 202;
                    break;
                case "GOMOKU_ALREADY_MATCHING":
                case 301:
                    message.code = 301;
                    break;
                case "GOMOKU_NOT_MATCHING":
                case 302:
                    message.code = 302;
                    break;
                case "GOMOKU_ALREADY_IN_ROOM":
                case 303:
                    message.code = 303;
                    break;
                case "GOMOKU_NOT_IN_ROOM":
                case 304:
                    message.code = 304;
                    break;
                case "GOMOKU_ROOM_NOT_FOUND":
                case 305:
                    message.code = 305;
                    break;
                case "GOMOKU_NOT_YOUR_TURN":
                case 306:
                    message.code = 306;
                    break;
                case "GOMOKU_CELL_OCCUPIED":
                case 307:
                    message.code = 307;
                    break;
                case "GOMOKU_GAME_ALREADY_OVER":
                case 308:
                    message.code = 308;
                    break;
                case "GOMOKU_DRAW_ALREADY_PENDING":
                case 309:
                    message.code = 309;
                    break;
                case "GOMOKU_DRAW_NOT_PENDING":
                case 310:
                    message.code = 310;
                    break;
                case "GOMOKU_DRAW_CANNOT_RESPOND_SELF":
                case 311:
                    message.code = 311;
                    break;
                }
                if (object.message != null)
                    message.message = String(object.message);
                return message;
            };

            /**
             * Creates a plain object from an AccountFailPush message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.AccountFailPush
             * @static
             * @param {simplegoactor.client.AccountFailPush} message AccountFailPush
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            AccountFailPush.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults) {
                    object.code = options.enums === String ? "ERROR_CODE_OK" : 0;
                    object.message = "";
                }
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    object.code = options.enums === String ? $root.simplegoactor.client.ErrorCode[message.code] === undefined ? message.code : $root.simplegoactor.client.ErrorCode[message.code] : message.code;
                if (message.message != null && Object.hasOwnProperty.call(message, "message"))
                    object.message = message.message;
                return object;
            };

            /**
             * Converts this AccountFailPush to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.AccountFailPush
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            AccountFailPush.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for AccountFailPush
             * @function getTypeUrl
             * @memberof simplegoactor.client.AccountFailPush
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            AccountFailPush.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.AccountFailPush";
            };

            return AccountFailPush;
        })();

        client.PlayerInfoPush = (function() {

            /**
             * Properties of a PlayerInfoPush.
             * @memberof simplegoactor.client
             * @interface IPlayerInfoPush
             * @property {number|Long|null} [player_id] PlayerInfoPush player_id
             * @property {string|null} [account] PlayerInfoPush account
             * @property {string|null} [nickname] PlayerInfoPush nickname
             * @property {number|Long|null} [beans] PlayerInfoPush beans
             * @property {number|null} [score] PlayerInfoPush score
             * @property {number|null} [win_count] PlayerInfoPush win_count
             * @property {number|null} [lose_count] PlayerInfoPush lose_count
             * @property {number|null} [draw_count] PlayerInfoPush draw_count
             * @property {string|null} [last_claim_day] PlayerInfoPush last_claim_day
             * @property {boolean|null} [can_claim_today] PlayerInfoPush can_claim_today
             * @property {boolean|null} [matching] PlayerInfoPush matching
             * @property {number|Long|null} [room_id] PlayerInfoPush room_id
             */

            /**
             * Constructs a new PlayerInfoPush.
             * @memberof simplegoactor.client
             * @classdesc Represents a PlayerInfoPush.
             * @implements IPlayerInfoPush
             * @constructor
             * @param {simplegoactor.client.IPlayerInfoPush=} [properties] Properties to set
             */
            function PlayerInfoPush(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * PlayerInfoPush player_id.
             * @member {number|Long} player_id
             * @memberof simplegoactor.client.PlayerInfoPush
             * @instance
             */
            PlayerInfoPush.prototype.player_id = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * PlayerInfoPush account.
             * @member {string} account
             * @memberof simplegoactor.client.PlayerInfoPush
             * @instance
             */
            PlayerInfoPush.prototype.account = "";

            /**
             * PlayerInfoPush nickname.
             * @member {string} nickname
             * @memberof simplegoactor.client.PlayerInfoPush
             * @instance
             */
            PlayerInfoPush.prototype.nickname = "";

            /**
             * PlayerInfoPush beans.
             * @member {number|Long} beans
             * @memberof simplegoactor.client.PlayerInfoPush
             * @instance
             */
            PlayerInfoPush.prototype.beans = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * PlayerInfoPush score.
             * @member {number} score
             * @memberof simplegoactor.client.PlayerInfoPush
             * @instance
             */
            PlayerInfoPush.prototype.score = 0;

            /**
             * PlayerInfoPush win_count.
             * @member {number} win_count
             * @memberof simplegoactor.client.PlayerInfoPush
             * @instance
             */
            PlayerInfoPush.prototype.win_count = 0;

            /**
             * PlayerInfoPush lose_count.
             * @member {number} lose_count
             * @memberof simplegoactor.client.PlayerInfoPush
             * @instance
             */
            PlayerInfoPush.prototype.lose_count = 0;

            /**
             * PlayerInfoPush draw_count.
             * @member {number} draw_count
             * @memberof simplegoactor.client.PlayerInfoPush
             * @instance
             */
            PlayerInfoPush.prototype.draw_count = 0;

            /**
             * PlayerInfoPush last_claim_day.
             * @member {string} last_claim_day
             * @memberof simplegoactor.client.PlayerInfoPush
             * @instance
             */
            PlayerInfoPush.prototype.last_claim_day = "";

            /**
             * PlayerInfoPush can_claim_today.
             * @member {boolean} can_claim_today
             * @memberof simplegoactor.client.PlayerInfoPush
             * @instance
             */
            PlayerInfoPush.prototype.can_claim_today = false;

            /**
             * PlayerInfoPush matching.
             * @member {boolean} matching
             * @memberof simplegoactor.client.PlayerInfoPush
             * @instance
             */
            PlayerInfoPush.prototype.matching = false;

            /**
             * PlayerInfoPush room_id.
             * @member {number|Long} room_id
             * @memberof simplegoactor.client.PlayerInfoPush
             * @instance
             */
            PlayerInfoPush.prototype.room_id = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * Creates a new PlayerInfoPush instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.PlayerInfoPush
             * @static
             * @param {simplegoactor.client.IPlayerInfoPush=} [properties] Properties to set
             * @returns {simplegoactor.client.PlayerInfoPush} PlayerInfoPush instance
             */
            PlayerInfoPush.create = function create(properties) {
                return new PlayerInfoPush(properties);
            };

            /**
             * Encodes the specified PlayerInfoPush message. Does not implicitly {@link simplegoactor.client.PlayerInfoPush.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.PlayerInfoPush
             * @static
             * @param {simplegoactor.client.IPlayerInfoPush} message PlayerInfoPush message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            PlayerInfoPush.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.player_id != null && Object.hasOwnProperty.call(message, "player_id"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int64(message.player_id);
                if (message.account != null && Object.hasOwnProperty.call(message, "account"))
                    writer.uint32(/* id 2, wireType 2 =*/18).string(message.account);
                if (message.nickname != null && Object.hasOwnProperty.call(message, "nickname"))
                    writer.uint32(/* id 3, wireType 2 =*/26).string(message.nickname);
                if (message.beans != null && Object.hasOwnProperty.call(message, "beans"))
                    writer.uint32(/* id 4, wireType 0 =*/32).int64(message.beans);
                if (message.score != null && Object.hasOwnProperty.call(message, "score"))
                    writer.uint32(/* id 5, wireType 0 =*/40).int32(message.score);
                if (message.win_count != null && Object.hasOwnProperty.call(message, "win_count"))
                    writer.uint32(/* id 6, wireType 0 =*/48).int32(message.win_count);
                if (message.lose_count != null && Object.hasOwnProperty.call(message, "lose_count"))
                    writer.uint32(/* id 7, wireType 0 =*/56).int32(message.lose_count);
                if (message.draw_count != null && Object.hasOwnProperty.call(message, "draw_count"))
                    writer.uint32(/* id 8, wireType 0 =*/64).int32(message.draw_count);
                if (message.last_claim_day != null && Object.hasOwnProperty.call(message, "last_claim_day"))
                    writer.uint32(/* id 9, wireType 2 =*/74).string(message.last_claim_day);
                if (message.can_claim_today != null && Object.hasOwnProperty.call(message, "can_claim_today"))
                    writer.uint32(/* id 10, wireType 0 =*/80).bool(message.can_claim_today);
                if (message.matching != null && Object.hasOwnProperty.call(message, "matching"))
                    writer.uint32(/* id 11, wireType 0 =*/88).bool(message.matching);
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    writer.uint32(/* id 12, wireType 0 =*/96).int64(message.room_id);
                return writer;
            };

            /**
             * Encodes the specified PlayerInfoPush message, length delimited. Does not implicitly {@link simplegoactor.client.PlayerInfoPush.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.PlayerInfoPush
             * @static
             * @param {simplegoactor.client.IPlayerInfoPush} message PlayerInfoPush message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            PlayerInfoPush.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a PlayerInfoPush message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.PlayerInfoPush
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.PlayerInfoPush} PlayerInfoPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            PlayerInfoPush.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.PlayerInfoPush();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.player_id = reader.int64();
                            break;
                        }
                    case 2: {
                            message.account = reader.string();
                            break;
                        }
                    case 3: {
                            message.nickname = reader.string();
                            break;
                        }
                    case 4: {
                            message.beans = reader.int64();
                            break;
                        }
                    case 5: {
                            message.score = reader.int32();
                            break;
                        }
                    case 6: {
                            message.win_count = reader.int32();
                            break;
                        }
                    case 7: {
                            message.lose_count = reader.int32();
                            break;
                        }
                    case 8: {
                            message.draw_count = reader.int32();
                            break;
                        }
                    case 9: {
                            message.last_claim_day = reader.string();
                            break;
                        }
                    case 10: {
                            message.can_claim_today = reader.bool();
                            break;
                        }
                    case 11: {
                            message.matching = reader.bool();
                            break;
                        }
                    case 12: {
                            message.room_id = reader.int64();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a PlayerInfoPush message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.PlayerInfoPush
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.PlayerInfoPush} PlayerInfoPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            PlayerInfoPush.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a PlayerInfoPush message.
             * @function verify
             * @memberof simplegoactor.client.PlayerInfoPush
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            PlayerInfoPush.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.player_id != null && Object.hasOwnProperty.call(message, "player_id"))
                    if (!$util.isInteger(message.player_id) && !(message.player_id && $util.isInteger(message.player_id.low) && $util.isInteger(message.player_id.high)))
                        return "player_id: integer|Long expected";
                if (message.account != null && Object.hasOwnProperty.call(message, "account"))
                    if (!$util.isString(message.account))
                        return "account: string expected";
                if (message.nickname != null && Object.hasOwnProperty.call(message, "nickname"))
                    if (!$util.isString(message.nickname))
                        return "nickname: string expected";
                if (message.beans != null && Object.hasOwnProperty.call(message, "beans"))
                    if (!$util.isInteger(message.beans) && !(message.beans && $util.isInteger(message.beans.low) && $util.isInteger(message.beans.high)))
                        return "beans: integer|Long expected";
                if (message.score != null && Object.hasOwnProperty.call(message, "score"))
                    if (!$util.isInteger(message.score))
                        return "score: integer expected";
                if (message.win_count != null && Object.hasOwnProperty.call(message, "win_count"))
                    if (!$util.isInteger(message.win_count))
                        return "win_count: integer expected";
                if (message.lose_count != null && Object.hasOwnProperty.call(message, "lose_count"))
                    if (!$util.isInteger(message.lose_count))
                        return "lose_count: integer expected";
                if (message.draw_count != null && Object.hasOwnProperty.call(message, "draw_count"))
                    if (!$util.isInteger(message.draw_count))
                        return "draw_count: integer expected";
                if (message.last_claim_day != null && Object.hasOwnProperty.call(message, "last_claim_day"))
                    if (!$util.isString(message.last_claim_day))
                        return "last_claim_day: string expected";
                if (message.can_claim_today != null && Object.hasOwnProperty.call(message, "can_claim_today"))
                    if (typeof message.can_claim_today !== "boolean")
                        return "can_claim_today: boolean expected";
                if (message.matching != null && Object.hasOwnProperty.call(message, "matching"))
                    if (typeof message.matching !== "boolean")
                        return "matching: boolean expected";
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    if (!$util.isInteger(message.room_id) && !(message.room_id && $util.isInteger(message.room_id.low) && $util.isInteger(message.room_id.high)))
                        return "room_id: integer|Long expected";
                return null;
            };

            /**
             * Creates a PlayerInfoPush message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.PlayerInfoPush
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.PlayerInfoPush} PlayerInfoPush
             */
            PlayerInfoPush.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.PlayerInfoPush)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.PlayerInfoPush: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.PlayerInfoPush();
                if (object.player_id != null)
                    if ($util.Long)
                        message.player_id = $util.Long.fromValue(object.player_id, false);
                    else if (typeof object.player_id === "string")
                        message.player_id = parseInt(object.player_id, 10);
                    else if (typeof object.player_id === "number")
                        message.player_id = object.player_id;
                    else if (typeof object.player_id === "object")
                        message.player_id = new $util.LongBits(object.player_id.low >>> 0, object.player_id.high >>> 0).toNumber();
                if (object.account != null)
                    message.account = String(object.account);
                if (object.nickname != null)
                    message.nickname = String(object.nickname);
                if (object.beans != null)
                    if ($util.Long)
                        message.beans = $util.Long.fromValue(object.beans, false);
                    else if (typeof object.beans === "string")
                        message.beans = parseInt(object.beans, 10);
                    else if (typeof object.beans === "number")
                        message.beans = object.beans;
                    else if (typeof object.beans === "object")
                        message.beans = new $util.LongBits(object.beans.low >>> 0, object.beans.high >>> 0).toNumber();
                if (object.score != null)
                    message.score = object.score | 0;
                if (object.win_count != null)
                    message.win_count = object.win_count | 0;
                if (object.lose_count != null)
                    message.lose_count = object.lose_count | 0;
                if (object.draw_count != null)
                    message.draw_count = object.draw_count | 0;
                if (object.last_claim_day != null)
                    message.last_claim_day = String(object.last_claim_day);
                if (object.can_claim_today != null)
                    message.can_claim_today = Boolean(object.can_claim_today);
                if (object.matching != null)
                    message.matching = Boolean(object.matching);
                if (object.room_id != null)
                    if ($util.Long)
                        message.room_id = $util.Long.fromValue(object.room_id, false);
                    else if (typeof object.room_id === "string")
                        message.room_id = parseInt(object.room_id, 10);
                    else if (typeof object.room_id === "number")
                        message.room_id = object.room_id;
                    else if (typeof object.room_id === "object")
                        message.room_id = new $util.LongBits(object.room_id.low >>> 0, object.room_id.high >>> 0).toNumber();
                return message;
            };

            /**
             * Creates a plain object from a PlayerInfoPush message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.PlayerInfoPush
             * @static
             * @param {simplegoactor.client.PlayerInfoPush} message PlayerInfoPush
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            PlayerInfoPush.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults) {
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.player_id = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.player_id = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                    object.account = "";
                    object.nickname = "";
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.beans = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.beans = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                    object.score = 0;
                    object.win_count = 0;
                    object.lose_count = 0;
                    object.draw_count = 0;
                    object.last_claim_day = "";
                    object.can_claim_today = false;
                    object.matching = false;
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.room_id = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.room_id = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                }
                if (message.player_id != null && Object.hasOwnProperty.call(message, "player_id"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.player_id = typeof message.player_id === "number" ? BigInt(message.player_id) : $util.Long.fromBits(message.player_id.low >>> 0, message.player_id.high >>> 0, false).toBigInt();
                    else if (typeof message.player_id === "number")
                        object.player_id = options.longs === String ? String(message.player_id) : message.player_id;
                    else
                        object.player_id = options.longs === String ? $util.Long.prototype.toString.call(message.player_id) : options.longs === Number ? new $util.LongBits(message.player_id.low >>> 0, message.player_id.high >>> 0).toNumber() : message.player_id;
                if (message.account != null && Object.hasOwnProperty.call(message, "account"))
                    object.account = message.account;
                if (message.nickname != null && Object.hasOwnProperty.call(message, "nickname"))
                    object.nickname = message.nickname;
                if (message.beans != null && Object.hasOwnProperty.call(message, "beans"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.beans = typeof message.beans === "number" ? BigInt(message.beans) : $util.Long.fromBits(message.beans.low >>> 0, message.beans.high >>> 0, false).toBigInt();
                    else if (typeof message.beans === "number")
                        object.beans = options.longs === String ? String(message.beans) : message.beans;
                    else
                        object.beans = options.longs === String ? $util.Long.prototype.toString.call(message.beans) : options.longs === Number ? new $util.LongBits(message.beans.low >>> 0, message.beans.high >>> 0).toNumber() : message.beans;
                if (message.score != null && Object.hasOwnProperty.call(message, "score"))
                    object.score = message.score;
                if (message.win_count != null && Object.hasOwnProperty.call(message, "win_count"))
                    object.win_count = message.win_count;
                if (message.lose_count != null && Object.hasOwnProperty.call(message, "lose_count"))
                    object.lose_count = message.lose_count;
                if (message.draw_count != null && Object.hasOwnProperty.call(message, "draw_count"))
                    object.draw_count = message.draw_count;
                if (message.last_claim_day != null && Object.hasOwnProperty.call(message, "last_claim_day"))
                    object.last_claim_day = message.last_claim_day;
                if (message.can_claim_today != null && Object.hasOwnProperty.call(message, "can_claim_today"))
                    object.can_claim_today = message.can_claim_today;
                if (message.matching != null && Object.hasOwnProperty.call(message, "matching"))
                    object.matching = message.matching;
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.room_id = typeof message.room_id === "number" ? BigInt(message.room_id) : $util.Long.fromBits(message.room_id.low >>> 0, message.room_id.high >>> 0, false).toBigInt();
                    else if (typeof message.room_id === "number")
                        object.room_id = options.longs === String ? String(message.room_id) : message.room_id;
                    else
                        object.room_id = options.longs === String ? $util.Long.prototype.toString.call(message.room_id) : options.longs === Number ? new $util.LongBits(message.room_id.low >>> 0, message.room_id.high >>> 0).toNumber() : message.room_id;
                return object;
            };

            /**
             * Converts this PlayerInfoPush to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.PlayerInfoPush
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            PlayerInfoPush.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for PlayerInfoPush
             * @function getTypeUrl
             * @memberof simplegoactor.client.PlayerInfoPush
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            PlayerInfoPush.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.PlayerInfoPush";
            };

            return PlayerInfoPush;
        })();

        client.PlayerLoginFinishPush = (function() {

            /**
             * Properties of a PlayerLoginFinishPush.
             * @memberof simplegoactor.client
             * @interface IPlayerLoginFinishPush
             * @property {number|Long|null} [player_id] PlayerLoginFinishPush player_id
             * @property {boolean|null} [has_active_room] PlayerLoginFinishPush has_active_room
             * @property {number|Long|null} [active_room_id] PlayerLoginFinishPush active_room_id
             */

            /**
             * Constructs a new PlayerLoginFinishPush.
             * @memberof simplegoactor.client
             * @classdesc Represents a PlayerLoginFinishPush.
             * @implements IPlayerLoginFinishPush
             * @constructor
             * @param {simplegoactor.client.IPlayerLoginFinishPush=} [properties] Properties to set
             */
            function PlayerLoginFinishPush(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * PlayerLoginFinishPush player_id.
             * @member {number|Long} player_id
             * @memberof simplegoactor.client.PlayerLoginFinishPush
             * @instance
             */
            PlayerLoginFinishPush.prototype.player_id = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * PlayerLoginFinishPush has_active_room.
             * @member {boolean} has_active_room
             * @memberof simplegoactor.client.PlayerLoginFinishPush
             * @instance
             */
            PlayerLoginFinishPush.prototype.has_active_room = false;

            /**
             * PlayerLoginFinishPush active_room_id.
             * @member {number|Long} active_room_id
             * @memberof simplegoactor.client.PlayerLoginFinishPush
             * @instance
             */
            PlayerLoginFinishPush.prototype.active_room_id = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * Creates a new PlayerLoginFinishPush instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.PlayerLoginFinishPush
             * @static
             * @param {simplegoactor.client.IPlayerLoginFinishPush=} [properties] Properties to set
             * @returns {simplegoactor.client.PlayerLoginFinishPush} PlayerLoginFinishPush instance
             */
            PlayerLoginFinishPush.create = function create(properties) {
                return new PlayerLoginFinishPush(properties);
            };

            /**
             * Encodes the specified PlayerLoginFinishPush message. Does not implicitly {@link simplegoactor.client.PlayerLoginFinishPush.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.PlayerLoginFinishPush
             * @static
             * @param {simplegoactor.client.IPlayerLoginFinishPush} message PlayerLoginFinishPush message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            PlayerLoginFinishPush.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.player_id != null && Object.hasOwnProperty.call(message, "player_id"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int64(message.player_id);
                if (message.has_active_room != null && Object.hasOwnProperty.call(message, "has_active_room"))
                    writer.uint32(/* id 2, wireType 0 =*/16).bool(message.has_active_room);
                if (message.active_room_id != null && Object.hasOwnProperty.call(message, "active_room_id"))
                    writer.uint32(/* id 3, wireType 0 =*/24).int64(message.active_room_id);
                return writer;
            };

            /**
             * Encodes the specified PlayerLoginFinishPush message, length delimited. Does not implicitly {@link simplegoactor.client.PlayerLoginFinishPush.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.PlayerLoginFinishPush
             * @static
             * @param {simplegoactor.client.IPlayerLoginFinishPush} message PlayerLoginFinishPush message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            PlayerLoginFinishPush.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a PlayerLoginFinishPush message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.PlayerLoginFinishPush
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.PlayerLoginFinishPush} PlayerLoginFinishPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            PlayerLoginFinishPush.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.PlayerLoginFinishPush();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.player_id = reader.int64();
                            break;
                        }
                    case 2: {
                            message.has_active_room = reader.bool();
                            break;
                        }
                    case 3: {
                            message.active_room_id = reader.int64();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a PlayerLoginFinishPush message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.PlayerLoginFinishPush
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.PlayerLoginFinishPush} PlayerLoginFinishPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            PlayerLoginFinishPush.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a PlayerLoginFinishPush message.
             * @function verify
             * @memberof simplegoactor.client.PlayerLoginFinishPush
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            PlayerLoginFinishPush.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.player_id != null && Object.hasOwnProperty.call(message, "player_id"))
                    if (!$util.isInteger(message.player_id) && !(message.player_id && $util.isInteger(message.player_id.low) && $util.isInteger(message.player_id.high)))
                        return "player_id: integer|Long expected";
                if (message.has_active_room != null && Object.hasOwnProperty.call(message, "has_active_room"))
                    if (typeof message.has_active_room !== "boolean")
                        return "has_active_room: boolean expected";
                if (message.active_room_id != null && Object.hasOwnProperty.call(message, "active_room_id"))
                    if (!$util.isInteger(message.active_room_id) && !(message.active_room_id && $util.isInteger(message.active_room_id.low) && $util.isInteger(message.active_room_id.high)))
                        return "active_room_id: integer|Long expected";
                return null;
            };

            /**
             * Creates a PlayerLoginFinishPush message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.PlayerLoginFinishPush
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.PlayerLoginFinishPush} PlayerLoginFinishPush
             */
            PlayerLoginFinishPush.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.PlayerLoginFinishPush)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.PlayerLoginFinishPush: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.PlayerLoginFinishPush();
                if (object.player_id != null)
                    if ($util.Long)
                        message.player_id = $util.Long.fromValue(object.player_id, false);
                    else if (typeof object.player_id === "string")
                        message.player_id = parseInt(object.player_id, 10);
                    else if (typeof object.player_id === "number")
                        message.player_id = object.player_id;
                    else if (typeof object.player_id === "object")
                        message.player_id = new $util.LongBits(object.player_id.low >>> 0, object.player_id.high >>> 0).toNumber();
                if (object.has_active_room != null)
                    message.has_active_room = Boolean(object.has_active_room);
                if (object.active_room_id != null)
                    if ($util.Long)
                        message.active_room_id = $util.Long.fromValue(object.active_room_id, false);
                    else if (typeof object.active_room_id === "string")
                        message.active_room_id = parseInt(object.active_room_id, 10);
                    else if (typeof object.active_room_id === "number")
                        message.active_room_id = object.active_room_id;
                    else if (typeof object.active_room_id === "object")
                        message.active_room_id = new $util.LongBits(object.active_room_id.low >>> 0, object.active_room_id.high >>> 0).toNumber();
                return message;
            };

            /**
             * Creates a plain object from a PlayerLoginFinishPush message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.PlayerLoginFinishPush
             * @static
             * @param {simplegoactor.client.PlayerLoginFinishPush} message PlayerLoginFinishPush
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            PlayerLoginFinishPush.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults) {
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.player_id = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.player_id = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                    object.has_active_room = false;
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.active_room_id = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.active_room_id = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                }
                if (message.player_id != null && Object.hasOwnProperty.call(message, "player_id"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.player_id = typeof message.player_id === "number" ? BigInt(message.player_id) : $util.Long.fromBits(message.player_id.low >>> 0, message.player_id.high >>> 0, false).toBigInt();
                    else if (typeof message.player_id === "number")
                        object.player_id = options.longs === String ? String(message.player_id) : message.player_id;
                    else
                        object.player_id = options.longs === String ? $util.Long.prototype.toString.call(message.player_id) : options.longs === Number ? new $util.LongBits(message.player_id.low >>> 0, message.player_id.high >>> 0).toNumber() : message.player_id;
                if (message.has_active_room != null && Object.hasOwnProperty.call(message, "has_active_room"))
                    object.has_active_room = message.has_active_room;
                if (message.active_room_id != null && Object.hasOwnProperty.call(message, "active_room_id"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.active_room_id = typeof message.active_room_id === "number" ? BigInt(message.active_room_id) : $util.Long.fromBits(message.active_room_id.low >>> 0, message.active_room_id.high >>> 0, false).toBigInt();
                    else if (typeof message.active_room_id === "number")
                        object.active_room_id = options.longs === String ? String(message.active_room_id) : message.active_room_id;
                    else
                        object.active_room_id = options.longs === String ? $util.Long.prototype.toString.call(message.active_room_id) : options.longs === Number ? new $util.LongBits(message.active_room_id.low >>> 0, message.active_room_id.high >>> 0).toNumber() : message.active_room_id;
                return object;
            };

            /**
             * Converts this PlayerLoginFinishPush to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.PlayerLoginFinishPush
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            PlayerLoginFinishPush.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for PlayerLoginFinishPush
             * @function getTypeUrl
             * @memberof simplegoactor.client.PlayerLoginFinishPush
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            PlayerLoginFinishPush.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.PlayerLoginFinishPush";
            };

            return PlayerLoginFinishPush;
        })();

        /**
         * LogoutReason enum.
         * @name simplegoactor.client.LogoutReason
         * @enum {number}
         * @property {number} LOGOUT_REASON_NONE=0 LOGOUT_REASON_NONE value
         * @property {number} LOGOUT_OTHER_LOGIN=1 LOGOUT_OTHER_LOGIN value
         * @property {number} LOGOUT_SERVER_SHUTDOWN=2 LOGOUT_SERVER_SHUTDOWN value
         * @property {number} LOGOUT_HEARTBEAT_TIMEOUT=3 LOGOUT_HEARTBEAT_TIMEOUT value
         */
        client.LogoutReason = (function() {
            const valuesById = {}, values = Object.create(valuesById);
            values[valuesById[0] = "LOGOUT_REASON_NONE"] = 0;
            values[valuesById[1] = "LOGOUT_OTHER_LOGIN"] = 1;
            values[valuesById[2] = "LOGOUT_SERVER_SHUTDOWN"] = 2;
            values[valuesById[3] = "LOGOUT_HEARTBEAT_TIMEOUT"] = 3;
            return values;
        })();

        client.GomokuMatchStartReq = (function() {

            /**
             * Properties of a GomokuMatchStartReq.
             * @memberof simplegoactor.client
             * @interface IGomokuMatchStartReq
             */

            /**
             * Constructs a new GomokuMatchStartReq.
             * @memberof simplegoactor.client
             * @classdesc Represents a GomokuMatchStartReq.
             * @implements IGomokuMatchStartReq
             * @constructor
             * @param {simplegoactor.client.IGomokuMatchStartReq=} [properties] Properties to set
             */
            function GomokuMatchStartReq(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * Creates a new GomokuMatchStartReq instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.GomokuMatchStartReq
             * @static
             * @param {simplegoactor.client.IGomokuMatchStartReq=} [properties] Properties to set
             * @returns {simplegoactor.client.GomokuMatchStartReq} GomokuMatchStartReq instance
             */
            GomokuMatchStartReq.create = function create(properties) {
                return new GomokuMatchStartReq(properties);
            };

            /**
             * Encodes the specified GomokuMatchStartReq message. Does not implicitly {@link simplegoactor.client.GomokuMatchStartReq.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.GomokuMatchStartReq
             * @static
             * @param {simplegoactor.client.IGomokuMatchStartReq} message GomokuMatchStartReq message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuMatchStartReq.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                return writer;
            };

            /**
             * Encodes the specified GomokuMatchStartReq message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuMatchStartReq.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.GomokuMatchStartReq
             * @static
             * @param {simplegoactor.client.IGomokuMatchStartReq} message GomokuMatchStartReq message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuMatchStartReq.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a GomokuMatchStartReq message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.GomokuMatchStartReq
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.GomokuMatchStartReq} GomokuMatchStartReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuMatchStartReq.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.GomokuMatchStartReq();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a GomokuMatchStartReq message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.GomokuMatchStartReq
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.GomokuMatchStartReq} GomokuMatchStartReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuMatchStartReq.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a GomokuMatchStartReq message.
             * @function verify
             * @memberof simplegoactor.client.GomokuMatchStartReq
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            GomokuMatchStartReq.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                return null;
            };

            /**
             * Creates a GomokuMatchStartReq message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.GomokuMatchStartReq
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.GomokuMatchStartReq} GomokuMatchStartReq
             */
            GomokuMatchStartReq.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.GomokuMatchStartReq)
                    return object;
                return new $root.simplegoactor.client.GomokuMatchStartReq();
            };

            /**
             * Creates a plain object from a GomokuMatchStartReq message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.GomokuMatchStartReq
             * @static
             * @param {simplegoactor.client.GomokuMatchStartReq} message GomokuMatchStartReq
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            GomokuMatchStartReq.toObject = function toObject() {
                return {};
            };

            /**
             * Converts this GomokuMatchStartReq to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.GomokuMatchStartReq
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            GomokuMatchStartReq.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for GomokuMatchStartReq
             * @function getTypeUrl
             * @memberof simplegoactor.client.GomokuMatchStartReq
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            GomokuMatchStartReq.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.GomokuMatchStartReq";
            };

            return GomokuMatchStartReq;
        })();

        client.GomokuMatchStartResp = (function() {

            /**
             * Properties of a GomokuMatchStartResp.
             * @memberof simplegoactor.client
             * @interface IGomokuMatchStartResp
             * @property {simplegoactor.client.ErrorCode|null} [code] GomokuMatchStartResp code
             * @property {number|Long|null} [entry_fee] GomokuMatchStartResp entry_fee
             * @property {number|Long|null} [beans] GomokuMatchStartResp beans
             */

            /**
             * Constructs a new GomokuMatchStartResp.
             * @memberof simplegoactor.client
             * @classdesc Represents a GomokuMatchStartResp.
             * @implements IGomokuMatchStartResp
             * @constructor
             * @param {simplegoactor.client.IGomokuMatchStartResp=} [properties] Properties to set
             */
            function GomokuMatchStartResp(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * GomokuMatchStartResp code.
             * @member {simplegoactor.client.ErrorCode} code
             * @memberof simplegoactor.client.GomokuMatchStartResp
             * @instance
             */
            GomokuMatchStartResp.prototype.code = 0;

            /**
             * GomokuMatchStartResp entry_fee.
             * @member {number|Long} entry_fee
             * @memberof simplegoactor.client.GomokuMatchStartResp
             * @instance
             */
            GomokuMatchStartResp.prototype.entry_fee = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * GomokuMatchStartResp beans.
             * @member {number|Long} beans
             * @memberof simplegoactor.client.GomokuMatchStartResp
             * @instance
             */
            GomokuMatchStartResp.prototype.beans = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * Creates a new GomokuMatchStartResp instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.GomokuMatchStartResp
             * @static
             * @param {simplegoactor.client.IGomokuMatchStartResp=} [properties] Properties to set
             * @returns {simplegoactor.client.GomokuMatchStartResp} GomokuMatchStartResp instance
             */
            GomokuMatchStartResp.create = function create(properties) {
                return new GomokuMatchStartResp(properties);
            };

            /**
             * Encodes the specified GomokuMatchStartResp message. Does not implicitly {@link simplegoactor.client.GomokuMatchStartResp.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.GomokuMatchStartResp
             * @static
             * @param {simplegoactor.client.IGomokuMatchStartResp} message GomokuMatchStartResp message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuMatchStartResp.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int32(message.code);
                if (message.entry_fee != null && Object.hasOwnProperty.call(message, "entry_fee"))
                    writer.uint32(/* id 2, wireType 0 =*/16).int64(message.entry_fee);
                if (message.beans != null && Object.hasOwnProperty.call(message, "beans"))
                    writer.uint32(/* id 3, wireType 0 =*/24).int64(message.beans);
                return writer;
            };

            /**
             * Encodes the specified GomokuMatchStartResp message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuMatchStartResp.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.GomokuMatchStartResp
             * @static
             * @param {simplegoactor.client.IGomokuMatchStartResp} message GomokuMatchStartResp message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuMatchStartResp.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a GomokuMatchStartResp message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.GomokuMatchStartResp
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.GomokuMatchStartResp} GomokuMatchStartResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuMatchStartResp.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.GomokuMatchStartResp();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.code = reader.int32();
                            break;
                        }
                    case 2: {
                            message.entry_fee = reader.int64();
                            break;
                        }
                    case 3: {
                            message.beans = reader.int64();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a GomokuMatchStartResp message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.GomokuMatchStartResp
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.GomokuMatchStartResp} GomokuMatchStartResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuMatchStartResp.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a GomokuMatchStartResp message.
             * @function verify
             * @memberof simplegoactor.client.GomokuMatchStartResp
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            GomokuMatchStartResp.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    switch (message.code) {
                    default:
                        return "code: enum value expected";
                    case 0:
                    case 1:
                    case 2:
                    case 3:
                    case 4:
                    case 101:
                    case 102:
                    case 103:
                    case 104:
                    case 201:
                    case 202:
                    case 301:
                    case 302:
                    case 303:
                    case 304:
                    case 305:
                    case 306:
                    case 307:
                    case 308:
                    case 309:
                    case 310:
                    case 311:
                        break;
                    }
                if (message.entry_fee != null && Object.hasOwnProperty.call(message, "entry_fee"))
                    if (!$util.isInteger(message.entry_fee) && !(message.entry_fee && $util.isInteger(message.entry_fee.low) && $util.isInteger(message.entry_fee.high)))
                        return "entry_fee: integer|Long expected";
                if (message.beans != null && Object.hasOwnProperty.call(message, "beans"))
                    if (!$util.isInteger(message.beans) && !(message.beans && $util.isInteger(message.beans.low) && $util.isInteger(message.beans.high)))
                        return "beans: integer|Long expected";
                return null;
            };

            /**
             * Creates a GomokuMatchStartResp message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.GomokuMatchStartResp
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.GomokuMatchStartResp} GomokuMatchStartResp
             */
            GomokuMatchStartResp.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.GomokuMatchStartResp)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.GomokuMatchStartResp: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.GomokuMatchStartResp();
                switch (object.code) {
                default:
                    if (typeof object.code === "number") {
                        message.code = object.code;
                        break;
                    }
                    break;
                case "ERROR_CODE_OK":
                case 0:
                    message.code = 0;
                    break;
                case "ERROR_CODE_UNKNOWN":
                case 1:
                    message.code = 1;
                    break;
                case "ERROR_CODE_INVALID_PARAM":
                case 2:
                    message.code = 2;
                    break;
                case "ERROR_CODE_NOT_LOGGED_IN":
                case 3:
                    message.code = 3;
                    break;
                case "ERROR_CODE_SERVICE_UNAVAILABLE":
                case 4:
                    message.code = 4;
                    break;
                case "LOGIN_ALREADY_LOGIN":
                case 101:
                    message.code = 101;
                    break;
                case "LOGIN_INVALID_ACCOUNT":
                case 102:
                    message.code = 102;
                    break;
                case "LOGIN_SECTOR_NOT_FOUND":
                case 103:
                    message.code = 103;
                    break;
                case "LOGIN_PLAYER_ALREADY_ONLINE":
                case 104:
                    message.code = 104;
                    break;
                case "DAILY_ALREADY_CLAIMED":
                case 201:
                    message.code = 201;
                    break;
                case "BEANS_NOT_ENOUGH":
                case 202:
                    message.code = 202;
                    break;
                case "GOMOKU_ALREADY_MATCHING":
                case 301:
                    message.code = 301;
                    break;
                case "GOMOKU_NOT_MATCHING":
                case 302:
                    message.code = 302;
                    break;
                case "GOMOKU_ALREADY_IN_ROOM":
                case 303:
                    message.code = 303;
                    break;
                case "GOMOKU_NOT_IN_ROOM":
                case 304:
                    message.code = 304;
                    break;
                case "GOMOKU_ROOM_NOT_FOUND":
                case 305:
                    message.code = 305;
                    break;
                case "GOMOKU_NOT_YOUR_TURN":
                case 306:
                    message.code = 306;
                    break;
                case "GOMOKU_CELL_OCCUPIED":
                case 307:
                    message.code = 307;
                    break;
                case "GOMOKU_GAME_ALREADY_OVER":
                case 308:
                    message.code = 308;
                    break;
                case "GOMOKU_DRAW_ALREADY_PENDING":
                case 309:
                    message.code = 309;
                    break;
                case "GOMOKU_DRAW_NOT_PENDING":
                case 310:
                    message.code = 310;
                    break;
                case "GOMOKU_DRAW_CANNOT_RESPOND_SELF":
                case 311:
                    message.code = 311;
                    break;
                }
                if (object.entry_fee != null)
                    if ($util.Long)
                        message.entry_fee = $util.Long.fromValue(object.entry_fee, false);
                    else if (typeof object.entry_fee === "string")
                        message.entry_fee = parseInt(object.entry_fee, 10);
                    else if (typeof object.entry_fee === "number")
                        message.entry_fee = object.entry_fee;
                    else if (typeof object.entry_fee === "object")
                        message.entry_fee = new $util.LongBits(object.entry_fee.low >>> 0, object.entry_fee.high >>> 0).toNumber();
                if (object.beans != null)
                    if ($util.Long)
                        message.beans = $util.Long.fromValue(object.beans, false);
                    else if (typeof object.beans === "string")
                        message.beans = parseInt(object.beans, 10);
                    else if (typeof object.beans === "number")
                        message.beans = object.beans;
                    else if (typeof object.beans === "object")
                        message.beans = new $util.LongBits(object.beans.low >>> 0, object.beans.high >>> 0).toNumber();
                return message;
            };

            /**
             * Creates a plain object from a GomokuMatchStartResp message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.GomokuMatchStartResp
             * @static
             * @param {simplegoactor.client.GomokuMatchStartResp} message GomokuMatchStartResp
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            GomokuMatchStartResp.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults) {
                    object.code = options.enums === String ? "ERROR_CODE_OK" : 0;
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.entry_fee = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.entry_fee = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.beans = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.beans = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                }
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    object.code = options.enums === String ? $root.simplegoactor.client.ErrorCode[message.code] === undefined ? message.code : $root.simplegoactor.client.ErrorCode[message.code] : message.code;
                if (message.entry_fee != null && Object.hasOwnProperty.call(message, "entry_fee"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.entry_fee = typeof message.entry_fee === "number" ? BigInt(message.entry_fee) : $util.Long.fromBits(message.entry_fee.low >>> 0, message.entry_fee.high >>> 0, false).toBigInt();
                    else if (typeof message.entry_fee === "number")
                        object.entry_fee = options.longs === String ? String(message.entry_fee) : message.entry_fee;
                    else
                        object.entry_fee = options.longs === String ? $util.Long.prototype.toString.call(message.entry_fee) : options.longs === Number ? new $util.LongBits(message.entry_fee.low >>> 0, message.entry_fee.high >>> 0).toNumber() : message.entry_fee;
                if (message.beans != null && Object.hasOwnProperty.call(message, "beans"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.beans = typeof message.beans === "number" ? BigInt(message.beans) : $util.Long.fromBits(message.beans.low >>> 0, message.beans.high >>> 0, false).toBigInt();
                    else if (typeof message.beans === "number")
                        object.beans = options.longs === String ? String(message.beans) : message.beans;
                    else
                        object.beans = options.longs === String ? $util.Long.prototype.toString.call(message.beans) : options.longs === Number ? new $util.LongBits(message.beans.low >>> 0, message.beans.high >>> 0).toNumber() : message.beans;
                return object;
            };

            /**
             * Converts this GomokuMatchStartResp to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.GomokuMatchStartResp
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            GomokuMatchStartResp.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for GomokuMatchStartResp
             * @function getTypeUrl
             * @memberof simplegoactor.client.GomokuMatchStartResp
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            GomokuMatchStartResp.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.GomokuMatchStartResp";
            };

            return GomokuMatchStartResp;
        })();

        client.GomokuMatchCancelReq = (function() {

            /**
             * Properties of a GomokuMatchCancelReq.
             * @memberof simplegoactor.client
             * @interface IGomokuMatchCancelReq
             */

            /**
             * Constructs a new GomokuMatchCancelReq.
             * @memberof simplegoactor.client
             * @classdesc Represents a GomokuMatchCancelReq.
             * @implements IGomokuMatchCancelReq
             * @constructor
             * @param {simplegoactor.client.IGomokuMatchCancelReq=} [properties] Properties to set
             */
            function GomokuMatchCancelReq(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * Creates a new GomokuMatchCancelReq instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.GomokuMatchCancelReq
             * @static
             * @param {simplegoactor.client.IGomokuMatchCancelReq=} [properties] Properties to set
             * @returns {simplegoactor.client.GomokuMatchCancelReq} GomokuMatchCancelReq instance
             */
            GomokuMatchCancelReq.create = function create(properties) {
                return new GomokuMatchCancelReq(properties);
            };

            /**
             * Encodes the specified GomokuMatchCancelReq message. Does not implicitly {@link simplegoactor.client.GomokuMatchCancelReq.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.GomokuMatchCancelReq
             * @static
             * @param {simplegoactor.client.IGomokuMatchCancelReq} message GomokuMatchCancelReq message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuMatchCancelReq.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                return writer;
            };

            /**
             * Encodes the specified GomokuMatchCancelReq message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuMatchCancelReq.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.GomokuMatchCancelReq
             * @static
             * @param {simplegoactor.client.IGomokuMatchCancelReq} message GomokuMatchCancelReq message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuMatchCancelReq.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a GomokuMatchCancelReq message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.GomokuMatchCancelReq
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.GomokuMatchCancelReq} GomokuMatchCancelReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuMatchCancelReq.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.GomokuMatchCancelReq();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a GomokuMatchCancelReq message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.GomokuMatchCancelReq
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.GomokuMatchCancelReq} GomokuMatchCancelReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuMatchCancelReq.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a GomokuMatchCancelReq message.
             * @function verify
             * @memberof simplegoactor.client.GomokuMatchCancelReq
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            GomokuMatchCancelReq.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                return null;
            };

            /**
             * Creates a GomokuMatchCancelReq message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.GomokuMatchCancelReq
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.GomokuMatchCancelReq} GomokuMatchCancelReq
             */
            GomokuMatchCancelReq.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.GomokuMatchCancelReq)
                    return object;
                return new $root.simplegoactor.client.GomokuMatchCancelReq();
            };

            /**
             * Creates a plain object from a GomokuMatchCancelReq message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.GomokuMatchCancelReq
             * @static
             * @param {simplegoactor.client.GomokuMatchCancelReq} message GomokuMatchCancelReq
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            GomokuMatchCancelReq.toObject = function toObject() {
                return {};
            };

            /**
             * Converts this GomokuMatchCancelReq to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.GomokuMatchCancelReq
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            GomokuMatchCancelReq.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for GomokuMatchCancelReq
             * @function getTypeUrl
             * @memberof simplegoactor.client.GomokuMatchCancelReq
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            GomokuMatchCancelReq.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.GomokuMatchCancelReq";
            };

            return GomokuMatchCancelReq;
        })();

        client.GomokuMatchCancelResp = (function() {

            /**
             * Properties of a GomokuMatchCancelResp.
             * @memberof simplegoactor.client
             * @interface IGomokuMatchCancelResp
             * @property {simplegoactor.client.ErrorCode|null} [code] GomokuMatchCancelResp code
             * @property {boolean|null} [refunded] GomokuMatchCancelResp refunded
             * @property {number|Long|null} [refund_beans] GomokuMatchCancelResp refund_beans
             * @property {number|Long|null} [beans] GomokuMatchCancelResp beans
             */

            /**
             * Constructs a new GomokuMatchCancelResp.
             * @memberof simplegoactor.client
             * @classdesc Represents a GomokuMatchCancelResp.
             * @implements IGomokuMatchCancelResp
             * @constructor
             * @param {simplegoactor.client.IGomokuMatchCancelResp=} [properties] Properties to set
             */
            function GomokuMatchCancelResp(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * GomokuMatchCancelResp code.
             * @member {simplegoactor.client.ErrorCode} code
             * @memberof simplegoactor.client.GomokuMatchCancelResp
             * @instance
             */
            GomokuMatchCancelResp.prototype.code = 0;

            /**
             * GomokuMatchCancelResp refunded.
             * @member {boolean} refunded
             * @memberof simplegoactor.client.GomokuMatchCancelResp
             * @instance
             */
            GomokuMatchCancelResp.prototype.refunded = false;

            /**
             * GomokuMatchCancelResp refund_beans.
             * @member {number|Long} refund_beans
             * @memberof simplegoactor.client.GomokuMatchCancelResp
             * @instance
             */
            GomokuMatchCancelResp.prototype.refund_beans = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * GomokuMatchCancelResp beans.
             * @member {number|Long} beans
             * @memberof simplegoactor.client.GomokuMatchCancelResp
             * @instance
             */
            GomokuMatchCancelResp.prototype.beans = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * Creates a new GomokuMatchCancelResp instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.GomokuMatchCancelResp
             * @static
             * @param {simplegoactor.client.IGomokuMatchCancelResp=} [properties] Properties to set
             * @returns {simplegoactor.client.GomokuMatchCancelResp} GomokuMatchCancelResp instance
             */
            GomokuMatchCancelResp.create = function create(properties) {
                return new GomokuMatchCancelResp(properties);
            };

            /**
             * Encodes the specified GomokuMatchCancelResp message. Does not implicitly {@link simplegoactor.client.GomokuMatchCancelResp.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.GomokuMatchCancelResp
             * @static
             * @param {simplegoactor.client.IGomokuMatchCancelResp} message GomokuMatchCancelResp message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuMatchCancelResp.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int32(message.code);
                if (message.refunded != null && Object.hasOwnProperty.call(message, "refunded"))
                    writer.uint32(/* id 2, wireType 0 =*/16).bool(message.refunded);
                if (message.refund_beans != null && Object.hasOwnProperty.call(message, "refund_beans"))
                    writer.uint32(/* id 3, wireType 0 =*/24).int64(message.refund_beans);
                if (message.beans != null && Object.hasOwnProperty.call(message, "beans"))
                    writer.uint32(/* id 4, wireType 0 =*/32).int64(message.beans);
                return writer;
            };

            /**
             * Encodes the specified GomokuMatchCancelResp message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuMatchCancelResp.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.GomokuMatchCancelResp
             * @static
             * @param {simplegoactor.client.IGomokuMatchCancelResp} message GomokuMatchCancelResp message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuMatchCancelResp.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a GomokuMatchCancelResp message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.GomokuMatchCancelResp
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.GomokuMatchCancelResp} GomokuMatchCancelResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuMatchCancelResp.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.GomokuMatchCancelResp();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.code = reader.int32();
                            break;
                        }
                    case 2: {
                            message.refunded = reader.bool();
                            break;
                        }
                    case 3: {
                            message.refund_beans = reader.int64();
                            break;
                        }
                    case 4: {
                            message.beans = reader.int64();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a GomokuMatchCancelResp message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.GomokuMatchCancelResp
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.GomokuMatchCancelResp} GomokuMatchCancelResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuMatchCancelResp.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a GomokuMatchCancelResp message.
             * @function verify
             * @memberof simplegoactor.client.GomokuMatchCancelResp
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            GomokuMatchCancelResp.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    switch (message.code) {
                    default:
                        return "code: enum value expected";
                    case 0:
                    case 1:
                    case 2:
                    case 3:
                    case 4:
                    case 101:
                    case 102:
                    case 103:
                    case 104:
                    case 201:
                    case 202:
                    case 301:
                    case 302:
                    case 303:
                    case 304:
                    case 305:
                    case 306:
                    case 307:
                    case 308:
                    case 309:
                    case 310:
                    case 311:
                        break;
                    }
                if (message.refunded != null && Object.hasOwnProperty.call(message, "refunded"))
                    if (typeof message.refunded !== "boolean")
                        return "refunded: boolean expected";
                if (message.refund_beans != null && Object.hasOwnProperty.call(message, "refund_beans"))
                    if (!$util.isInteger(message.refund_beans) && !(message.refund_beans && $util.isInteger(message.refund_beans.low) && $util.isInteger(message.refund_beans.high)))
                        return "refund_beans: integer|Long expected";
                if (message.beans != null && Object.hasOwnProperty.call(message, "beans"))
                    if (!$util.isInteger(message.beans) && !(message.beans && $util.isInteger(message.beans.low) && $util.isInteger(message.beans.high)))
                        return "beans: integer|Long expected";
                return null;
            };

            /**
             * Creates a GomokuMatchCancelResp message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.GomokuMatchCancelResp
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.GomokuMatchCancelResp} GomokuMatchCancelResp
             */
            GomokuMatchCancelResp.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.GomokuMatchCancelResp)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.GomokuMatchCancelResp: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.GomokuMatchCancelResp();
                switch (object.code) {
                default:
                    if (typeof object.code === "number") {
                        message.code = object.code;
                        break;
                    }
                    break;
                case "ERROR_CODE_OK":
                case 0:
                    message.code = 0;
                    break;
                case "ERROR_CODE_UNKNOWN":
                case 1:
                    message.code = 1;
                    break;
                case "ERROR_CODE_INVALID_PARAM":
                case 2:
                    message.code = 2;
                    break;
                case "ERROR_CODE_NOT_LOGGED_IN":
                case 3:
                    message.code = 3;
                    break;
                case "ERROR_CODE_SERVICE_UNAVAILABLE":
                case 4:
                    message.code = 4;
                    break;
                case "LOGIN_ALREADY_LOGIN":
                case 101:
                    message.code = 101;
                    break;
                case "LOGIN_INVALID_ACCOUNT":
                case 102:
                    message.code = 102;
                    break;
                case "LOGIN_SECTOR_NOT_FOUND":
                case 103:
                    message.code = 103;
                    break;
                case "LOGIN_PLAYER_ALREADY_ONLINE":
                case 104:
                    message.code = 104;
                    break;
                case "DAILY_ALREADY_CLAIMED":
                case 201:
                    message.code = 201;
                    break;
                case "BEANS_NOT_ENOUGH":
                case 202:
                    message.code = 202;
                    break;
                case "GOMOKU_ALREADY_MATCHING":
                case 301:
                    message.code = 301;
                    break;
                case "GOMOKU_NOT_MATCHING":
                case 302:
                    message.code = 302;
                    break;
                case "GOMOKU_ALREADY_IN_ROOM":
                case 303:
                    message.code = 303;
                    break;
                case "GOMOKU_NOT_IN_ROOM":
                case 304:
                    message.code = 304;
                    break;
                case "GOMOKU_ROOM_NOT_FOUND":
                case 305:
                    message.code = 305;
                    break;
                case "GOMOKU_NOT_YOUR_TURN":
                case 306:
                    message.code = 306;
                    break;
                case "GOMOKU_CELL_OCCUPIED":
                case 307:
                    message.code = 307;
                    break;
                case "GOMOKU_GAME_ALREADY_OVER":
                case 308:
                    message.code = 308;
                    break;
                case "GOMOKU_DRAW_ALREADY_PENDING":
                case 309:
                    message.code = 309;
                    break;
                case "GOMOKU_DRAW_NOT_PENDING":
                case 310:
                    message.code = 310;
                    break;
                case "GOMOKU_DRAW_CANNOT_RESPOND_SELF":
                case 311:
                    message.code = 311;
                    break;
                }
                if (object.refunded != null)
                    message.refunded = Boolean(object.refunded);
                if (object.refund_beans != null)
                    if ($util.Long)
                        message.refund_beans = $util.Long.fromValue(object.refund_beans, false);
                    else if (typeof object.refund_beans === "string")
                        message.refund_beans = parseInt(object.refund_beans, 10);
                    else if (typeof object.refund_beans === "number")
                        message.refund_beans = object.refund_beans;
                    else if (typeof object.refund_beans === "object")
                        message.refund_beans = new $util.LongBits(object.refund_beans.low >>> 0, object.refund_beans.high >>> 0).toNumber();
                if (object.beans != null)
                    if ($util.Long)
                        message.beans = $util.Long.fromValue(object.beans, false);
                    else if (typeof object.beans === "string")
                        message.beans = parseInt(object.beans, 10);
                    else if (typeof object.beans === "number")
                        message.beans = object.beans;
                    else if (typeof object.beans === "object")
                        message.beans = new $util.LongBits(object.beans.low >>> 0, object.beans.high >>> 0).toNumber();
                return message;
            };

            /**
             * Creates a plain object from a GomokuMatchCancelResp message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.GomokuMatchCancelResp
             * @static
             * @param {simplegoactor.client.GomokuMatchCancelResp} message GomokuMatchCancelResp
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            GomokuMatchCancelResp.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults) {
                    object.code = options.enums === String ? "ERROR_CODE_OK" : 0;
                    object.refunded = false;
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.refund_beans = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.refund_beans = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.beans = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.beans = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                }
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    object.code = options.enums === String ? $root.simplegoactor.client.ErrorCode[message.code] === undefined ? message.code : $root.simplegoactor.client.ErrorCode[message.code] : message.code;
                if (message.refunded != null && Object.hasOwnProperty.call(message, "refunded"))
                    object.refunded = message.refunded;
                if (message.refund_beans != null && Object.hasOwnProperty.call(message, "refund_beans"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.refund_beans = typeof message.refund_beans === "number" ? BigInt(message.refund_beans) : $util.Long.fromBits(message.refund_beans.low >>> 0, message.refund_beans.high >>> 0, false).toBigInt();
                    else if (typeof message.refund_beans === "number")
                        object.refund_beans = options.longs === String ? String(message.refund_beans) : message.refund_beans;
                    else
                        object.refund_beans = options.longs === String ? $util.Long.prototype.toString.call(message.refund_beans) : options.longs === Number ? new $util.LongBits(message.refund_beans.low >>> 0, message.refund_beans.high >>> 0).toNumber() : message.refund_beans;
                if (message.beans != null && Object.hasOwnProperty.call(message, "beans"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.beans = typeof message.beans === "number" ? BigInt(message.beans) : $util.Long.fromBits(message.beans.low >>> 0, message.beans.high >>> 0, false).toBigInt();
                    else if (typeof message.beans === "number")
                        object.beans = options.longs === String ? String(message.beans) : message.beans;
                    else
                        object.beans = options.longs === String ? $util.Long.prototype.toString.call(message.beans) : options.longs === Number ? new $util.LongBits(message.beans.low >>> 0, message.beans.high >>> 0).toNumber() : message.beans;
                return object;
            };

            /**
             * Converts this GomokuMatchCancelResp to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.GomokuMatchCancelResp
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            GomokuMatchCancelResp.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for GomokuMatchCancelResp
             * @function getTypeUrl
             * @memberof simplegoactor.client.GomokuMatchCancelResp
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            GomokuMatchCancelResp.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.GomokuMatchCancelResp";
            };

            return GomokuMatchCancelResp;
        })();

        client.GomokuMoveReq = (function() {

            /**
             * Properties of a GomokuMoveReq.
             * @memberof simplegoactor.client
             * @interface IGomokuMoveReq
             * @property {number|Long|null} [room_id] GomokuMoveReq room_id
             * @property {number|null} [row] GomokuMoveReq row
             * @property {number|null} [col] GomokuMoveReq col
             */

            /**
             * Constructs a new GomokuMoveReq.
             * @memberof simplegoactor.client
             * @classdesc Represents a GomokuMoveReq.
             * @implements IGomokuMoveReq
             * @constructor
             * @param {simplegoactor.client.IGomokuMoveReq=} [properties] Properties to set
             */
            function GomokuMoveReq(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * GomokuMoveReq room_id.
             * @member {number|Long} room_id
             * @memberof simplegoactor.client.GomokuMoveReq
             * @instance
             */
            GomokuMoveReq.prototype.room_id = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * GomokuMoveReq row.
             * @member {number} row
             * @memberof simplegoactor.client.GomokuMoveReq
             * @instance
             */
            GomokuMoveReq.prototype.row = 0;

            /**
             * GomokuMoveReq col.
             * @member {number} col
             * @memberof simplegoactor.client.GomokuMoveReq
             * @instance
             */
            GomokuMoveReq.prototype.col = 0;

            /**
             * Creates a new GomokuMoveReq instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.GomokuMoveReq
             * @static
             * @param {simplegoactor.client.IGomokuMoveReq=} [properties] Properties to set
             * @returns {simplegoactor.client.GomokuMoveReq} GomokuMoveReq instance
             */
            GomokuMoveReq.create = function create(properties) {
                return new GomokuMoveReq(properties);
            };

            /**
             * Encodes the specified GomokuMoveReq message. Does not implicitly {@link simplegoactor.client.GomokuMoveReq.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.GomokuMoveReq
             * @static
             * @param {simplegoactor.client.IGomokuMoveReq} message GomokuMoveReq message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuMoveReq.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int64(message.room_id);
                if (message.row != null && Object.hasOwnProperty.call(message, "row"))
                    writer.uint32(/* id 2, wireType 0 =*/16).int32(message.row);
                if (message.col != null && Object.hasOwnProperty.call(message, "col"))
                    writer.uint32(/* id 3, wireType 0 =*/24).int32(message.col);
                return writer;
            };

            /**
             * Encodes the specified GomokuMoveReq message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuMoveReq.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.GomokuMoveReq
             * @static
             * @param {simplegoactor.client.IGomokuMoveReq} message GomokuMoveReq message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuMoveReq.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a GomokuMoveReq message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.GomokuMoveReq
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.GomokuMoveReq} GomokuMoveReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuMoveReq.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.GomokuMoveReq();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.room_id = reader.int64();
                            break;
                        }
                    case 2: {
                            message.row = reader.int32();
                            break;
                        }
                    case 3: {
                            message.col = reader.int32();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a GomokuMoveReq message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.GomokuMoveReq
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.GomokuMoveReq} GomokuMoveReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuMoveReq.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a GomokuMoveReq message.
             * @function verify
             * @memberof simplegoactor.client.GomokuMoveReq
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            GomokuMoveReq.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    if (!$util.isInteger(message.room_id) && !(message.room_id && $util.isInteger(message.room_id.low) && $util.isInteger(message.room_id.high)))
                        return "room_id: integer|Long expected";
                if (message.row != null && Object.hasOwnProperty.call(message, "row"))
                    if (!$util.isInteger(message.row))
                        return "row: integer expected";
                if (message.col != null && Object.hasOwnProperty.call(message, "col"))
                    if (!$util.isInteger(message.col))
                        return "col: integer expected";
                return null;
            };

            /**
             * Creates a GomokuMoveReq message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.GomokuMoveReq
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.GomokuMoveReq} GomokuMoveReq
             */
            GomokuMoveReq.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.GomokuMoveReq)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.GomokuMoveReq: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.GomokuMoveReq();
                if (object.room_id != null)
                    if ($util.Long)
                        message.room_id = $util.Long.fromValue(object.room_id, false);
                    else if (typeof object.room_id === "string")
                        message.room_id = parseInt(object.room_id, 10);
                    else if (typeof object.room_id === "number")
                        message.room_id = object.room_id;
                    else if (typeof object.room_id === "object")
                        message.room_id = new $util.LongBits(object.room_id.low >>> 0, object.room_id.high >>> 0).toNumber();
                if (object.row != null)
                    message.row = object.row | 0;
                if (object.col != null)
                    message.col = object.col | 0;
                return message;
            };

            /**
             * Creates a plain object from a GomokuMoveReq message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.GomokuMoveReq
             * @static
             * @param {simplegoactor.client.GomokuMoveReq} message GomokuMoveReq
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            GomokuMoveReq.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults) {
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.room_id = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.room_id = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                    object.row = 0;
                    object.col = 0;
                }
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.room_id = typeof message.room_id === "number" ? BigInt(message.room_id) : $util.Long.fromBits(message.room_id.low >>> 0, message.room_id.high >>> 0, false).toBigInt();
                    else if (typeof message.room_id === "number")
                        object.room_id = options.longs === String ? String(message.room_id) : message.room_id;
                    else
                        object.room_id = options.longs === String ? $util.Long.prototype.toString.call(message.room_id) : options.longs === Number ? new $util.LongBits(message.room_id.low >>> 0, message.room_id.high >>> 0).toNumber() : message.room_id;
                if (message.row != null && Object.hasOwnProperty.call(message, "row"))
                    object.row = message.row;
                if (message.col != null && Object.hasOwnProperty.call(message, "col"))
                    object.col = message.col;
                return object;
            };

            /**
             * Converts this GomokuMoveReq to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.GomokuMoveReq
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            GomokuMoveReq.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for GomokuMoveReq
             * @function getTypeUrl
             * @memberof simplegoactor.client.GomokuMoveReq
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            GomokuMoveReq.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.GomokuMoveReq";
            };

            return GomokuMoveReq;
        })();

        client.GomokuMoveResp = (function() {

            /**
             * Properties of a GomokuMoveResp.
             * @memberof simplegoactor.client
             * @interface IGomokuMoveResp
             * @property {simplegoactor.client.ErrorCode|null} [code] GomokuMoveResp code
             */

            /**
             * Constructs a new GomokuMoveResp.
             * @memberof simplegoactor.client
             * @classdesc Represents a GomokuMoveResp.
             * @implements IGomokuMoveResp
             * @constructor
             * @param {simplegoactor.client.IGomokuMoveResp=} [properties] Properties to set
             */
            function GomokuMoveResp(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * GomokuMoveResp code.
             * @member {simplegoactor.client.ErrorCode} code
             * @memberof simplegoactor.client.GomokuMoveResp
             * @instance
             */
            GomokuMoveResp.prototype.code = 0;

            /**
             * Creates a new GomokuMoveResp instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.GomokuMoveResp
             * @static
             * @param {simplegoactor.client.IGomokuMoveResp=} [properties] Properties to set
             * @returns {simplegoactor.client.GomokuMoveResp} GomokuMoveResp instance
             */
            GomokuMoveResp.create = function create(properties) {
                return new GomokuMoveResp(properties);
            };

            /**
             * Encodes the specified GomokuMoveResp message. Does not implicitly {@link simplegoactor.client.GomokuMoveResp.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.GomokuMoveResp
             * @static
             * @param {simplegoactor.client.IGomokuMoveResp} message GomokuMoveResp message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuMoveResp.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int32(message.code);
                return writer;
            };

            /**
             * Encodes the specified GomokuMoveResp message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuMoveResp.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.GomokuMoveResp
             * @static
             * @param {simplegoactor.client.IGomokuMoveResp} message GomokuMoveResp message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuMoveResp.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a GomokuMoveResp message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.GomokuMoveResp
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.GomokuMoveResp} GomokuMoveResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuMoveResp.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.GomokuMoveResp();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.code = reader.int32();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a GomokuMoveResp message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.GomokuMoveResp
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.GomokuMoveResp} GomokuMoveResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuMoveResp.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a GomokuMoveResp message.
             * @function verify
             * @memberof simplegoactor.client.GomokuMoveResp
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            GomokuMoveResp.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    switch (message.code) {
                    default:
                        return "code: enum value expected";
                    case 0:
                    case 1:
                    case 2:
                    case 3:
                    case 4:
                    case 101:
                    case 102:
                    case 103:
                    case 104:
                    case 201:
                    case 202:
                    case 301:
                    case 302:
                    case 303:
                    case 304:
                    case 305:
                    case 306:
                    case 307:
                    case 308:
                    case 309:
                    case 310:
                    case 311:
                        break;
                    }
                return null;
            };

            /**
             * Creates a GomokuMoveResp message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.GomokuMoveResp
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.GomokuMoveResp} GomokuMoveResp
             */
            GomokuMoveResp.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.GomokuMoveResp)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.GomokuMoveResp: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.GomokuMoveResp();
                switch (object.code) {
                default:
                    if (typeof object.code === "number") {
                        message.code = object.code;
                        break;
                    }
                    break;
                case "ERROR_CODE_OK":
                case 0:
                    message.code = 0;
                    break;
                case "ERROR_CODE_UNKNOWN":
                case 1:
                    message.code = 1;
                    break;
                case "ERROR_CODE_INVALID_PARAM":
                case 2:
                    message.code = 2;
                    break;
                case "ERROR_CODE_NOT_LOGGED_IN":
                case 3:
                    message.code = 3;
                    break;
                case "ERROR_CODE_SERVICE_UNAVAILABLE":
                case 4:
                    message.code = 4;
                    break;
                case "LOGIN_ALREADY_LOGIN":
                case 101:
                    message.code = 101;
                    break;
                case "LOGIN_INVALID_ACCOUNT":
                case 102:
                    message.code = 102;
                    break;
                case "LOGIN_SECTOR_NOT_FOUND":
                case 103:
                    message.code = 103;
                    break;
                case "LOGIN_PLAYER_ALREADY_ONLINE":
                case 104:
                    message.code = 104;
                    break;
                case "DAILY_ALREADY_CLAIMED":
                case 201:
                    message.code = 201;
                    break;
                case "BEANS_NOT_ENOUGH":
                case 202:
                    message.code = 202;
                    break;
                case "GOMOKU_ALREADY_MATCHING":
                case 301:
                    message.code = 301;
                    break;
                case "GOMOKU_NOT_MATCHING":
                case 302:
                    message.code = 302;
                    break;
                case "GOMOKU_ALREADY_IN_ROOM":
                case 303:
                    message.code = 303;
                    break;
                case "GOMOKU_NOT_IN_ROOM":
                case 304:
                    message.code = 304;
                    break;
                case "GOMOKU_ROOM_NOT_FOUND":
                case 305:
                    message.code = 305;
                    break;
                case "GOMOKU_NOT_YOUR_TURN":
                case 306:
                    message.code = 306;
                    break;
                case "GOMOKU_CELL_OCCUPIED":
                case 307:
                    message.code = 307;
                    break;
                case "GOMOKU_GAME_ALREADY_OVER":
                case 308:
                    message.code = 308;
                    break;
                case "GOMOKU_DRAW_ALREADY_PENDING":
                case 309:
                    message.code = 309;
                    break;
                case "GOMOKU_DRAW_NOT_PENDING":
                case 310:
                    message.code = 310;
                    break;
                case "GOMOKU_DRAW_CANNOT_RESPOND_SELF":
                case 311:
                    message.code = 311;
                    break;
                }
                return message;
            };

            /**
             * Creates a plain object from a GomokuMoveResp message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.GomokuMoveResp
             * @static
             * @param {simplegoactor.client.GomokuMoveResp} message GomokuMoveResp
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            GomokuMoveResp.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults)
                    object.code = options.enums === String ? "ERROR_CODE_OK" : 0;
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    object.code = options.enums === String ? $root.simplegoactor.client.ErrorCode[message.code] === undefined ? message.code : $root.simplegoactor.client.ErrorCode[message.code] : message.code;
                return object;
            };

            /**
             * Converts this GomokuMoveResp to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.GomokuMoveResp
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            GomokuMoveResp.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for GomokuMoveResp
             * @function getTypeUrl
             * @memberof simplegoactor.client.GomokuMoveResp
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            GomokuMoveResp.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.GomokuMoveResp";
            };

            return GomokuMoveResp;
        })();

        client.GomokuResignReq = (function() {

            /**
             * Properties of a GomokuResignReq.
             * @memberof simplegoactor.client
             * @interface IGomokuResignReq
             * @property {number|Long|null} [room_id] GomokuResignReq room_id
             */

            /**
             * Constructs a new GomokuResignReq.
             * @memberof simplegoactor.client
             * @classdesc Represents a GomokuResignReq.
             * @implements IGomokuResignReq
             * @constructor
             * @param {simplegoactor.client.IGomokuResignReq=} [properties] Properties to set
             */
            function GomokuResignReq(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * GomokuResignReq room_id.
             * @member {number|Long} room_id
             * @memberof simplegoactor.client.GomokuResignReq
             * @instance
             */
            GomokuResignReq.prototype.room_id = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * Creates a new GomokuResignReq instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.GomokuResignReq
             * @static
             * @param {simplegoactor.client.IGomokuResignReq=} [properties] Properties to set
             * @returns {simplegoactor.client.GomokuResignReq} GomokuResignReq instance
             */
            GomokuResignReq.create = function create(properties) {
                return new GomokuResignReq(properties);
            };

            /**
             * Encodes the specified GomokuResignReq message. Does not implicitly {@link simplegoactor.client.GomokuResignReq.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.GomokuResignReq
             * @static
             * @param {simplegoactor.client.IGomokuResignReq} message GomokuResignReq message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuResignReq.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int64(message.room_id);
                return writer;
            };

            /**
             * Encodes the specified GomokuResignReq message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuResignReq.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.GomokuResignReq
             * @static
             * @param {simplegoactor.client.IGomokuResignReq} message GomokuResignReq message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuResignReq.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a GomokuResignReq message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.GomokuResignReq
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.GomokuResignReq} GomokuResignReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuResignReq.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.GomokuResignReq();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.room_id = reader.int64();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a GomokuResignReq message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.GomokuResignReq
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.GomokuResignReq} GomokuResignReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuResignReq.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a GomokuResignReq message.
             * @function verify
             * @memberof simplegoactor.client.GomokuResignReq
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            GomokuResignReq.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    if (!$util.isInteger(message.room_id) && !(message.room_id && $util.isInteger(message.room_id.low) && $util.isInteger(message.room_id.high)))
                        return "room_id: integer|Long expected";
                return null;
            };

            /**
             * Creates a GomokuResignReq message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.GomokuResignReq
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.GomokuResignReq} GomokuResignReq
             */
            GomokuResignReq.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.GomokuResignReq)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.GomokuResignReq: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.GomokuResignReq();
                if (object.room_id != null)
                    if ($util.Long)
                        message.room_id = $util.Long.fromValue(object.room_id, false);
                    else if (typeof object.room_id === "string")
                        message.room_id = parseInt(object.room_id, 10);
                    else if (typeof object.room_id === "number")
                        message.room_id = object.room_id;
                    else if (typeof object.room_id === "object")
                        message.room_id = new $util.LongBits(object.room_id.low >>> 0, object.room_id.high >>> 0).toNumber();
                return message;
            };

            /**
             * Creates a plain object from a GomokuResignReq message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.GomokuResignReq
             * @static
             * @param {simplegoactor.client.GomokuResignReq} message GomokuResignReq
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            GomokuResignReq.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults)
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.room_id = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.room_id = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.room_id = typeof message.room_id === "number" ? BigInt(message.room_id) : $util.Long.fromBits(message.room_id.low >>> 0, message.room_id.high >>> 0, false).toBigInt();
                    else if (typeof message.room_id === "number")
                        object.room_id = options.longs === String ? String(message.room_id) : message.room_id;
                    else
                        object.room_id = options.longs === String ? $util.Long.prototype.toString.call(message.room_id) : options.longs === Number ? new $util.LongBits(message.room_id.low >>> 0, message.room_id.high >>> 0).toNumber() : message.room_id;
                return object;
            };

            /**
             * Converts this GomokuResignReq to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.GomokuResignReq
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            GomokuResignReq.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for GomokuResignReq
             * @function getTypeUrl
             * @memberof simplegoactor.client.GomokuResignReq
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            GomokuResignReq.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.GomokuResignReq";
            };

            return GomokuResignReq;
        })();

        client.GomokuResignResp = (function() {

            /**
             * Properties of a GomokuResignResp.
             * @memberof simplegoactor.client
             * @interface IGomokuResignResp
             * @property {simplegoactor.client.ErrorCode|null} [code] GomokuResignResp code
             */

            /**
             * Constructs a new GomokuResignResp.
             * @memberof simplegoactor.client
             * @classdesc Represents a GomokuResignResp.
             * @implements IGomokuResignResp
             * @constructor
             * @param {simplegoactor.client.IGomokuResignResp=} [properties] Properties to set
             */
            function GomokuResignResp(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * GomokuResignResp code.
             * @member {simplegoactor.client.ErrorCode} code
             * @memberof simplegoactor.client.GomokuResignResp
             * @instance
             */
            GomokuResignResp.prototype.code = 0;

            /**
             * Creates a new GomokuResignResp instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.GomokuResignResp
             * @static
             * @param {simplegoactor.client.IGomokuResignResp=} [properties] Properties to set
             * @returns {simplegoactor.client.GomokuResignResp} GomokuResignResp instance
             */
            GomokuResignResp.create = function create(properties) {
                return new GomokuResignResp(properties);
            };

            /**
             * Encodes the specified GomokuResignResp message. Does not implicitly {@link simplegoactor.client.GomokuResignResp.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.GomokuResignResp
             * @static
             * @param {simplegoactor.client.IGomokuResignResp} message GomokuResignResp message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuResignResp.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int32(message.code);
                return writer;
            };

            /**
             * Encodes the specified GomokuResignResp message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuResignResp.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.GomokuResignResp
             * @static
             * @param {simplegoactor.client.IGomokuResignResp} message GomokuResignResp message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuResignResp.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a GomokuResignResp message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.GomokuResignResp
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.GomokuResignResp} GomokuResignResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuResignResp.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.GomokuResignResp();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.code = reader.int32();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a GomokuResignResp message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.GomokuResignResp
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.GomokuResignResp} GomokuResignResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuResignResp.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a GomokuResignResp message.
             * @function verify
             * @memberof simplegoactor.client.GomokuResignResp
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            GomokuResignResp.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    switch (message.code) {
                    default:
                        return "code: enum value expected";
                    case 0:
                    case 1:
                    case 2:
                    case 3:
                    case 4:
                    case 101:
                    case 102:
                    case 103:
                    case 104:
                    case 201:
                    case 202:
                    case 301:
                    case 302:
                    case 303:
                    case 304:
                    case 305:
                    case 306:
                    case 307:
                    case 308:
                    case 309:
                    case 310:
                    case 311:
                        break;
                    }
                return null;
            };

            /**
             * Creates a GomokuResignResp message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.GomokuResignResp
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.GomokuResignResp} GomokuResignResp
             */
            GomokuResignResp.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.GomokuResignResp)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.GomokuResignResp: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.GomokuResignResp();
                switch (object.code) {
                default:
                    if (typeof object.code === "number") {
                        message.code = object.code;
                        break;
                    }
                    break;
                case "ERROR_CODE_OK":
                case 0:
                    message.code = 0;
                    break;
                case "ERROR_CODE_UNKNOWN":
                case 1:
                    message.code = 1;
                    break;
                case "ERROR_CODE_INVALID_PARAM":
                case 2:
                    message.code = 2;
                    break;
                case "ERROR_CODE_NOT_LOGGED_IN":
                case 3:
                    message.code = 3;
                    break;
                case "ERROR_CODE_SERVICE_UNAVAILABLE":
                case 4:
                    message.code = 4;
                    break;
                case "LOGIN_ALREADY_LOGIN":
                case 101:
                    message.code = 101;
                    break;
                case "LOGIN_INVALID_ACCOUNT":
                case 102:
                    message.code = 102;
                    break;
                case "LOGIN_SECTOR_NOT_FOUND":
                case 103:
                    message.code = 103;
                    break;
                case "LOGIN_PLAYER_ALREADY_ONLINE":
                case 104:
                    message.code = 104;
                    break;
                case "DAILY_ALREADY_CLAIMED":
                case 201:
                    message.code = 201;
                    break;
                case "BEANS_NOT_ENOUGH":
                case 202:
                    message.code = 202;
                    break;
                case "GOMOKU_ALREADY_MATCHING":
                case 301:
                    message.code = 301;
                    break;
                case "GOMOKU_NOT_MATCHING":
                case 302:
                    message.code = 302;
                    break;
                case "GOMOKU_ALREADY_IN_ROOM":
                case 303:
                    message.code = 303;
                    break;
                case "GOMOKU_NOT_IN_ROOM":
                case 304:
                    message.code = 304;
                    break;
                case "GOMOKU_ROOM_NOT_FOUND":
                case 305:
                    message.code = 305;
                    break;
                case "GOMOKU_NOT_YOUR_TURN":
                case 306:
                    message.code = 306;
                    break;
                case "GOMOKU_CELL_OCCUPIED":
                case 307:
                    message.code = 307;
                    break;
                case "GOMOKU_GAME_ALREADY_OVER":
                case 308:
                    message.code = 308;
                    break;
                case "GOMOKU_DRAW_ALREADY_PENDING":
                case 309:
                    message.code = 309;
                    break;
                case "GOMOKU_DRAW_NOT_PENDING":
                case 310:
                    message.code = 310;
                    break;
                case "GOMOKU_DRAW_CANNOT_RESPOND_SELF":
                case 311:
                    message.code = 311;
                    break;
                }
                return message;
            };

            /**
             * Creates a plain object from a GomokuResignResp message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.GomokuResignResp
             * @static
             * @param {simplegoactor.client.GomokuResignResp} message GomokuResignResp
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            GomokuResignResp.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults)
                    object.code = options.enums === String ? "ERROR_CODE_OK" : 0;
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    object.code = options.enums === String ? $root.simplegoactor.client.ErrorCode[message.code] === undefined ? message.code : $root.simplegoactor.client.ErrorCode[message.code] : message.code;
                return object;
            };

            /**
             * Converts this GomokuResignResp to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.GomokuResignResp
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            GomokuResignResp.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for GomokuResignResp
             * @function getTypeUrl
             * @memberof simplegoactor.client.GomokuResignResp
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            GomokuResignResp.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.GomokuResignResp";
            };

            return GomokuResignResp;
        })();

        client.GomokuDrawOfferReq = (function() {

            /**
             * Properties of a GomokuDrawOfferReq.
             * @memberof simplegoactor.client
             * @interface IGomokuDrawOfferReq
             * @property {number|Long|null} [room_id] GomokuDrawOfferReq room_id
             */

            /**
             * Constructs a new GomokuDrawOfferReq.
             * @memberof simplegoactor.client
             * @classdesc Represents a GomokuDrawOfferReq.
             * @implements IGomokuDrawOfferReq
             * @constructor
             * @param {simplegoactor.client.IGomokuDrawOfferReq=} [properties] Properties to set
             */
            function GomokuDrawOfferReq(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * GomokuDrawOfferReq room_id.
             * @member {number|Long} room_id
             * @memberof simplegoactor.client.GomokuDrawOfferReq
             * @instance
             */
            GomokuDrawOfferReq.prototype.room_id = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * Creates a new GomokuDrawOfferReq instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.GomokuDrawOfferReq
             * @static
             * @param {simplegoactor.client.IGomokuDrawOfferReq=} [properties] Properties to set
             * @returns {simplegoactor.client.GomokuDrawOfferReq} GomokuDrawOfferReq instance
             */
            GomokuDrawOfferReq.create = function create(properties) {
                return new GomokuDrawOfferReq(properties);
            };

            /**
             * Encodes the specified GomokuDrawOfferReq message. Does not implicitly {@link simplegoactor.client.GomokuDrawOfferReq.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.GomokuDrawOfferReq
             * @static
             * @param {simplegoactor.client.IGomokuDrawOfferReq} message GomokuDrawOfferReq message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuDrawOfferReq.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int64(message.room_id);
                return writer;
            };

            /**
             * Encodes the specified GomokuDrawOfferReq message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuDrawOfferReq.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.GomokuDrawOfferReq
             * @static
             * @param {simplegoactor.client.IGomokuDrawOfferReq} message GomokuDrawOfferReq message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuDrawOfferReq.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a GomokuDrawOfferReq message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.GomokuDrawOfferReq
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.GomokuDrawOfferReq} GomokuDrawOfferReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuDrawOfferReq.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.GomokuDrawOfferReq();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.room_id = reader.int64();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a GomokuDrawOfferReq message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.GomokuDrawOfferReq
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.GomokuDrawOfferReq} GomokuDrawOfferReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuDrawOfferReq.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a GomokuDrawOfferReq message.
             * @function verify
             * @memberof simplegoactor.client.GomokuDrawOfferReq
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            GomokuDrawOfferReq.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    if (!$util.isInteger(message.room_id) && !(message.room_id && $util.isInteger(message.room_id.low) && $util.isInteger(message.room_id.high)))
                        return "room_id: integer|Long expected";
                return null;
            };

            /**
             * Creates a GomokuDrawOfferReq message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.GomokuDrawOfferReq
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.GomokuDrawOfferReq} GomokuDrawOfferReq
             */
            GomokuDrawOfferReq.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.GomokuDrawOfferReq)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.GomokuDrawOfferReq: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.GomokuDrawOfferReq();
                if (object.room_id != null)
                    if ($util.Long)
                        message.room_id = $util.Long.fromValue(object.room_id, false);
                    else if (typeof object.room_id === "string")
                        message.room_id = parseInt(object.room_id, 10);
                    else if (typeof object.room_id === "number")
                        message.room_id = object.room_id;
                    else if (typeof object.room_id === "object")
                        message.room_id = new $util.LongBits(object.room_id.low >>> 0, object.room_id.high >>> 0).toNumber();
                return message;
            };

            /**
             * Creates a plain object from a GomokuDrawOfferReq message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.GomokuDrawOfferReq
             * @static
             * @param {simplegoactor.client.GomokuDrawOfferReq} message GomokuDrawOfferReq
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            GomokuDrawOfferReq.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults)
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.room_id = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.room_id = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.room_id = typeof message.room_id === "number" ? BigInt(message.room_id) : $util.Long.fromBits(message.room_id.low >>> 0, message.room_id.high >>> 0, false).toBigInt();
                    else if (typeof message.room_id === "number")
                        object.room_id = options.longs === String ? String(message.room_id) : message.room_id;
                    else
                        object.room_id = options.longs === String ? $util.Long.prototype.toString.call(message.room_id) : options.longs === Number ? new $util.LongBits(message.room_id.low >>> 0, message.room_id.high >>> 0).toNumber() : message.room_id;
                return object;
            };

            /**
             * Converts this GomokuDrawOfferReq to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.GomokuDrawOfferReq
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            GomokuDrawOfferReq.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for GomokuDrawOfferReq
             * @function getTypeUrl
             * @memberof simplegoactor.client.GomokuDrawOfferReq
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            GomokuDrawOfferReq.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.GomokuDrawOfferReq";
            };

            return GomokuDrawOfferReq;
        })();

        client.GomokuDrawOfferResp = (function() {

            /**
             * Properties of a GomokuDrawOfferResp.
             * @memberof simplegoactor.client
             * @interface IGomokuDrawOfferResp
             * @property {simplegoactor.client.ErrorCode|null} [code] GomokuDrawOfferResp code
             */

            /**
             * Constructs a new GomokuDrawOfferResp.
             * @memberof simplegoactor.client
             * @classdesc Represents a GomokuDrawOfferResp.
             * @implements IGomokuDrawOfferResp
             * @constructor
             * @param {simplegoactor.client.IGomokuDrawOfferResp=} [properties] Properties to set
             */
            function GomokuDrawOfferResp(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * GomokuDrawOfferResp code.
             * @member {simplegoactor.client.ErrorCode} code
             * @memberof simplegoactor.client.GomokuDrawOfferResp
             * @instance
             */
            GomokuDrawOfferResp.prototype.code = 0;

            /**
             * Creates a new GomokuDrawOfferResp instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.GomokuDrawOfferResp
             * @static
             * @param {simplegoactor.client.IGomokuDrawOfferResp=} [properties] Properties to set
             * @returns {simplegoactor.client.GomokuDrawOfferResp} GomokuDrawOfferResp instance
             */
            GomokuDrawOfferResp.create = function create(properties) {
                return new GomokuDrawOfferResp(properties);
            };

            /**
             * Encodes the specified GomokuDrawOfferResp message. Does not implicitly {@link simplegoactor.client.GomokuDrawOfferResp.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.GomokuDrawOfferResp
             * @static
             * @param {simplegoactor.client.IGomokuDrawOfferResp} message GomokuDrawOfferResp message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuDrawOfferResp.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int32(message.code);
                return writer;
            };

            /**
             * Encodes the specified GomokuDrawOfferResp message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuDrawOfferResp.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.GomokuDrawOfferResp
             * @static
             * @param {simplegoactor.client.IGomokuDrawOfferResp} message GomokuDrawOfferResp message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuDrawOfferResp.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a GomokuDrawOfferResp message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.GomokuDrawOfferResp
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.GomokuDrawOfferResp} GomokuDrawOfferResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuDrawOfferResp.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.GomokuDrawOfferResp();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.code = reader.int32();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a GomokuDrawOfferResp message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.GomokuDrawOfferResp
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.GomokuDrawOfferResp} GomokuDrawOfferResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuDrawOfferResp.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a GomokuDrawOfferResp message.
             * @function verify
             * @memberof simplegoactor.client.GomokuDrawOfferResp
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            GomokuDrawOfferResp.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    switch (message.code) {
                    default:
                        return "code: enum value expected";
                    case 0:
                    case 1:
                    case 2:
                    case 3:
                    case 4:
                    case 101:
                    case 102:
                    case 103:
                    case 104:
                    case 201:
                    case 202:
                    case 301:
                    case 302:
                    case 303:
                    case 304:
                    case 305:
                    case 306:
                    case 307:
                    case 308:
                    case 309:
                    case 310:
                    case 311:
                        break;
                    }
                return null;
            };

            /**
             * Creates a GomokuDrawOfferResp message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.GomokuDrawOfferResp
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.GomokuDrawOfferResp} GomokuDrawOfferResp
             */
            GomokuDrawOfferResp.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.GomokuDrawOfferResp)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.GomokuDrawOfferResp: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.GomokuDrawOfferResp();
                switch (object.code) {
                default:
                    if (typeof object.code === "number") {
                        message.code = object.code;
                        break;
                    }
                    break;
                case "ERROR_CODE_OK":
                case 0:
                    message.code = 0;
                    break;
                case "ERROR_CODE_UNKNOWN":
                case 1:
                    message.code = 1;
                    break;
                case "ERROR_CODE_INVALID_PARAM":
                case 2:
                    message.code = 2;
                    break;
                case "ERROR_CODE_NOT_LOGGED_IN":
                case 3:
                    message.code = 3;
                    break;
                case "ERROR_CODE_SERVICE_UNAVAILABLE":
                case 4:
                    message.code = 4;
                    break;
                case "LOGIN_ALREADY_LOGIN":
                case 101:
                    message.code = 101;
                    break;
                case "LOGIN_INVALID_ACCOUNT":
                case 102:
                    message.code = 102;
                    break;
                case "LOGIN_SECTOR_NOT_FOUND":
                case 103:
                    message.code = 103;
                    break;
                case "LOGIN_PLAYER_ALREADY_ONLINE":
                case 104:
                    message.code = 104;
                    break;
                case "DAILY_ALREADY_CLAIMED":
                case 201:
                    message.code = 201;
                    break;
                case "BEANS_NOT_ENOUGH":
                case 202:
                    message.code = 202;
                    break;
                case "GOMOKU_ALREADY_MATCHING":
                case 301:
                    message.code = 301;
                    break;
                case "GOMOKU_NOT_MATCHING":
                case 302:
                    message.code = 302;
                    break;
                case "GOMOKU_ALREADY_IN_ROOM":
                case 303:
                    message.code = 303;
                    break;
                case "GOMOKU_NOT_IN_ROOM":
                case 304:
                    message.code = 304;
                    break;
                case "GOMOKU_ROOM_NOT_FOUND":
                case 305:
                    message.code = 305;
                    break;
                case "GOMOKU_NOT_YOUR_TURN":
                case 306:
                    message.code = 306;
                    break;
                case "GOMOKU_CELL_OCCUPIED":
                case 307:
                    message.code = 307;
                    break;
                case "GOMOKU_GAME_ALREADY_OVER":
                case 308:
                    message.code = 308;
                    break;
                case "GOMOKU_DRAW_ALREADY_PENDING":
                case 309:
                    message.code = 309;
                    break;
                case "GOMOKU_DRAW_NOT_PENDING":
                case 310:
                    message.code = 310;
                    break;
                case "GOMOKU_DRAW_CANNOT_RESPOND_SELF":
                case 311:
                    message.code = 311;
                    break;
                }
                return message;
            };

            /**
             * Creates a plain object from a GomokuDrawOfferResp message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.GomokuDrawOfferResp
             * @static
             * @param {simplegoactor.client.GomokuDrawOfferResp} message GomokuDrawOfferResp
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            GomokuDrawOfferResp.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults)
                    object.code = options.enums === String ? "ERROR_CODE_OK" : 0;
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    object.code = options.enums === String ? $root.simplegoactor.client.ErrorCode[message.code] === undefined ? message.code : $root.simplegoactor.client.ErrorCode[message.code] : message.code;
                return object;
            };

            /**
             * Converts this GomokuDrawOfferResp to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.GomokuDrawOfferResp
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            GomokuDrawOfferResp.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for GomokuDrawOfferResp
             * @function getTypeUrl
             * @memberof simplegoactor.client.GomokuDrawOfferResp
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            GomokuDrawOfferResp.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.GomokuDrawOfferResp";
            };

            return GomokuDrawOfferResp;
        })();

        client.GomokuDrawRespondReq = (function() {

            /**
             * Properties of a GomokuDrawRespondReq.
             * @memberof simplegoactor.client
             * @interface IGomokuDrawRespondReq
             * @property {number|Long|null} [room_id] GomokuDrawRespondReq room_id
             * @property {boolean|null} [accept] GomokuDrawRespondReq accept
             */

            /**
             * Constructs a new GomokuDrawRespondReq.
             * @memberof simplegoactor.client
             * @classdesc Represents a GomokuDrawRespondReq.
             * @implements IGomokuDrawRespondReq
             * @constructor
             * @param {simplegoactor.client.IGomokuDrawRespondReq=} [properties] Properties to set
             */
            function GomokuDrawRespondReq(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * GomokuDrawRespondReq room_id.
             * @member {number|Long} room_id
             * @memberof simplegoactor.client.GomokuDrawRespondReq
             * @instance
             */
            GomokuDrawRespondReq.prototype.room_id = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * GomokuDrawRespondReq accept.
             * @member {boolean} accept
             * @memberof simplegoactor.client.GomokuDrawRespondReq
             * @instance
             */
            GomokuDrawRespondReq.prototype.accept = false;

            /**
             * Creates a new GomokuDrawRespondReq instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.GomokuDrawRespondReq
             * @static
             * @param {simplegoactor.client.IGomokuDrawRespondReq=} [properties] Properties to set
             * @returns {simplegoactor.client.GomokuDrawRespondReq} GomokuDrawRespondReq instance
             */
            GomokuDrawRespondReq.create = function create(properties) {
                return new GomokuDrawRespondReq(properties);
            };

            /**
             * Encodes the specified GomokuDrawRespondReq message. Does not implicitly {@link simplegoactor.client.GomokuDrawRespondReq.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.GomokuDrawRespondReq
             * @static
             * @param {simplegoactor.client.IGomokuDrawRespondReq} message GomokuDrawRespondReq message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuDrawRespondReq.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int64(message.room_id);
                if (message.accept != null && Object.hasOwnProperty.call(message, "accept"))
                    writer.uint32(/* id 2, wireType 0 =*/16).bool(message.accept);
                return writer;
            };

            /**
             * Encodes the specified GomokuDrawRespondReq message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuDrawRespondReq.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.GomokuDrawRespondReq
             * @static
             * @param {simplegoactor.client.IGomokuDrawRespondReq} message GomokuDrawRespondReq message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuDrawRespondReq.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a GomokuDrawRespondReq message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.GomokuDrawRespondReq
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.GomokuDrawRespondReq} GomokuDrawRespondReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuDrawRespondReq.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.GomokuDrawRespondReq();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.room_id = reader.int64();
                            break;
                        }
                    case 2: {
                            message.accept = reader.bool();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a GomokuDrawRespondReq message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.GomokuDrawRespondReq
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.GomokuDrawRespondReq} GomokuDrawRespondReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuDrawRespondReq.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a GomokuDrawRespondReq message.
             * @function verify
             * @memberof simplegoactor.client.GomokuDrawRespondReq
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            GomokuDrawRespondReq.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    if (!$util.isInteger(message.room_id) && !(message.room_id && $util.isInteger(message.room_id.low) && $util.isInteger(message.room_id.high)))
                        return "room_id: integer|Long expected";
                if (message.accept != null && Object.hasOwnProperty.call(message, "accept"))
                    if (typeof message.accept !== "boolean")
                        return "accept: boolean expected";
                return null;
            };

            /**
             * Creates a GomokuDrawRespondReq message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.GomokuDrawRespondReq
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.GomokuDrawRespondReq} GomokuDrawRespondReq
             */
            GomokuDrawRespondReq.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.GomokuDrawRespondReq)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.GomokuDrawRespondReq: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.GomokuDrawRespondReq();
                if (object.room_id != null)
                    if ($util.Long)
                        message.room_id = $util.Long.fromValue(object.room_id, false);
                    else if (typeof object.room_id === "string")
                        message.room_id = parseInt(object.room_id, 10);
                    else if (typeof object.room_id === "number")
                        message.room_id = object.room_id;
                    else if (typeof object.room_id === "object")
                        message.room_id = new $util.LongBits(object.room_id.low >>> 0, object.room_id.high >>> 0).toNumber();
                if (object.accept != null)
                    message.accept = Boolean(object.accept);
                return message;
            };

            /**
             * Creates a plain object from a GomokuDrawRespondReq message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.GomokuDrawRespondReq
             * @static
             * @param {simplegoactor.client.GomokuDrawRespondReq} message GomokuDrawRespondReq
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            GomokuDrawRespondReq.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults) {
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.room_id = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.room_id = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                    object.accept = false;
                }
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.room_id = typeof message.room_id === "number" ? BigInt(message.room_id) : $util.Long.fromBits(message.room_id.low >>> 0, message.room_id.high >>> 0, false).toBigInt();
                    else if (typeof message.room_id === "number")
                        object.room_id = options.longs === String ? String(message.room_id) : message.room_id;
                    else
                        object.room_id = options.longs === String ? $util.Long.prototype.toString.call(message.room_id) : options.longs === Number ? new $util.LongBits(message.room_id.low >>> 0, message.room_id.high >>> 0).toNumber() : message.room_id;
                if (message.accept != null && Object.hasOwnProperty.call(message, "accept"))
                    object.accept = message.accept;
                return object;
            };

            /**
             * Converts this GomokuDrawRespondReq to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.GomokuDrawRespondReq
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            GomokuDrawRespondReq.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for GomokuDrawRespondReq
             * @function getTypeUrl
             * @memberof simplegoactor.client.GomokuDrawRespondReq
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            GomokuDrawRespondReq.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.GomokuDrawRespondReq";
            };

            return GomokuDrawRespondReq;
        })();

        client.GomokuDrawRespondResp = (function() {

            /**
             * Properties of a GomokuDrawRespondResp.
             * @memberof simplegoactor.client
             * @interface IGomokuDrawRespondResp
             * @property {simplegoactor.client.ErrorCode|null} [code] GomokuDrawRespondResp code
             */

            /**
             * Constructs a new GomokuDrawRespondResp.
             * @memberof simplegoactor.client
             * @classdesc Represents a GomokuDrawRespondResp.
             * @implements IGomokuDrawRespondResp
             * @constructor
             * @param {simplegoactor.client.IGomokuDrawRespondResp=} [properties] Properties to set
             */
            function GomokuDrawRespondResp(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * GomokuDrawRespondResp code.
             * @member {simplegoactor.client.ErrorCode} code
             * @memberof simplegoactor.client.GomokuDrawRespondResp
             * @instance
             */
            GomokuDrawRespondResp.prototype.code = 0;

            /**
             * Creates a new GomokuDrawRespondResp instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.GomokuDrawRespondResp
             * @static
             * @param {simplegoactor.client.IGomokuDrawRespondResp=} [properties] Properties to set
             * @returns {simplegoactor.client.GomokuDrawRespondResp} GomokuDrawRespondResp instance
             */
            GomokuDrawRespondResp.create = function create(properties) {
                return new GomokuDrawRespondResp(properties);
            };

            /**
             * Encodes the specified GomokuDrawRespondResp message. Does not implicitly {@link simplegoactor.client.GomokuDrawRespondResp.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.GomokuDrawRespondResp
             * @static
             * @param {simplegoactor.client.IGomokuDrawRespondResp} message GomokuDrawRespondResp message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuDrawRespondResp.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int32(message.code);
                return writer;
            };

            /**
             * Encodes the specified GomokuDrawRespondResp message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuDrawRespondResp.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.GomokuDrawRespondResp
             * @static
             * @param {simplegoactor.client.IGomokuDrawRespondResp} message GomokuDrawRespondResp message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuDrawRespondResp.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a GomokuDrawRespondResp message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.GomokuDrawRespondResp
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.GomokuDrawRespondResp} GomokuDrawRespondResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuDrawRespondResp.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.GomokuDrawRespondResp();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.code = reader.int32();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a GomokuDrawRespondResp message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.GomokuDrawRespondResp
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.GomokuDrawRespondResp} GomokuDrawRespondResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuDrawRespondResp.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a GomokuDrawRespondResp message.
             * @function verify
             * @memberof simplegoactor.client.GomokuDrawRespondResp
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            GomokuDrawRespondResp.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    switch (message.code) {
                    default:
                        return "code: enum value expected";
                    case 0:
                    case 1:
                    case 2:
                    case 3:
                    case 4:
                    case 101:
                    case 102:
                    case 103:
                    case 104:
                    case 201:
                    case 202:
                    case 301:
                    case 302:
                    case 303:
                    case 304:
                    case 305:
                    case 306:
                    case 307:
                    case 308:
                    case 309:
                    case 310:
                    case 311:
                        break;
                    }
                return null;
            };

            /**
             * Creates a GomokuDrawRespondResp message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.GomokuDrawRespondResp
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.GomokuDrawRespondResp} GomokuDrawRespondResp
             */
            GomokuDrawRespondResp.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.GomokuDrawRespondResp)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.GomokuDrawRespondResp: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.GomokuDrawRespondResp();
                switch (object.code) {
                default:
                    if (typeof object.code === "number") {
                        message.code = object.code;
                        break;
                    }
                    break;
                case "ERROR_CODE_OK":
                case 0:
                    message.code = 0;
                    break;
                case "ERROR_CODE_UNKNOWN":
                case 1:
                    message.code = 1;
                    break;
                case "ERROR_CODE_INVALID_PARAM":
                case 2:
                    message.code = 2;
                    break;
                case "ERROR_CODE_NOT_LOGGED_IN":
                case 3:
                    message.code = 3;
                    break;
                case "ERROR_CODE_SERVICE_UNAVAILABLE":
                case 4:
                    message.code = 4;
                    break;
                case "LOGIN_ALREADY_LOGIN":
                case 101:
                    message.code = 101;
                    break;
                case "LOGIN_INVALID_ACCOUNT":
                case 102:
                    message.code = 102;
                    break;
                case "LOGIN_SECTOR_NOT_FOUND":
                case 103:
                    message.code = 103;
                    break;
                case "LOGIN_PLAYER_ALREADY_ONLINE":
                case 104:
                    message.code = 104;
                    break;
                case "DAILY_ALREADY_CLAIMED":
                case 201:
                    message.code = 201;
                    break;
                case "BEANS_NOT_ENOUGH":
                case 202:
                    message.code = 202;
                    break;
                case "GOMOKU_ALREADY_MATCHING":
                case 301:
                    message.code = 301;
                    break;
                case "GOMOKU_NOT_MATCHING":
                case 302:
                    message.code = 302;
                    break;
                case "GOMOKU_ALREADY_IN_ROOM":
                case 303:
                    message.code = 303;
                    break;
                case "GOMOKU_NOT_IN_ROOM":
                case 304:
                    message.code = 304;
                    break;
                case "GOMOKU_ROOM_NOT_FOUND":
                case 305:
                    message.code = 305;
                    break;
                case "GOMOKU_NOT_YOUR_TURN":
                case 306:
                    message.code = 306;
                    break;
                case "GOMOKU_CELL_OCCUPIED":
                case 307:
                    message.code = 307;
                    break;
                case "GOMOKU_GAME_ALREADY_OVER":
                case 308:
                    message.code = 308;
                    break;
                case "GOMOKU_DRAW_ALREADY_PENDING":
                case 309:
                    message.code = 309;
                    break;
                case "GOMOKU_DRAW_NOT_PENDING":
                case 310:
                    message.code = 310;
                    break;
                case "GOMOKU_DRAW_CANNOT_RESPOND_SELF":
                case 311:
                    message.code = 311;
                    break;
                }
                return message;
            };

            /**
             * Creates a plain object from a GomokuDrawRespondResp message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.GomokuDrawRespondResp
             * @static
             * @param {simplegoactor.client.GomokuDrawRespondResp} message GomokuDrawRespondResp
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            GomokuDrawRespondResp.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults)
                    object.code = options.enums === String ? "ERROR_CODE_OK" : 0;
                if (message.code != null && Object.hasOwnProperty.call(message, "code"))
                    object.code = options.enums === String ? $root.simplegoactor.client.ErrorCode[message.code] === undefined ? message.code : $root.simplegoactor.client.ErrorCode[message.code] : message.code;
                return object;
            };

            /**
             * Converts this GomokuDrawRespondResp to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.GomokuDrawRespondResp
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            GomokuDrawRespondResp.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for GomokuDrawRespondResp
             * @function getTypeUrl
             * @memberof simplegoactor.client.GomokuDrawRespondResp
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            GomokuDrawRespondResp.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.GomokuDrawRespondResp";
            };

            return GomokuDrawRespondResp;
        })();

        client.GomokuMatchSuccessPush = (function() {

            /**
             * Properties of a GomokuMatchSuccessPush.
             * @memberof simplegoactor.client
             * @interface IGomokuMatchSuccessPush
             * @property {number|Long|null} [room_id] GomokuMatchSuccessPush room_id
             * @property {simplegoactor.client.GomokuColor|null} [my_color] GomokuMatchSuccessPush my_color
             */

            /**
             * Constructs a new GomokuMatchSuccessPush.
             * @memberof simplegoactor.client
             * @classdesc Represents a GomokuMatchSuccessPush.
             * @implements IGomokuMatchSuccessPush
             * @constructor
             * @param {simplegoactor.client.IGomokuMatchSuccessPush=} [properties] Properties to set
             */
            function GomokuMatchSuccessPush(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * GomokuMatchSuccessPush room_id.
             * @member {number|Long} room_id
             * @memberof simplegoactor.client.GomokuMatchSuccessPush
             * @instance
             */
            GomokuMatchSuccessPush.prototype.room_id = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * GomokuMatchSuccessPush my_color.
             * @member {simplegoactor.client.GomokuColor} my_color
             * @memberof simplegoactor.client.GomokuMatchSuccessPush
             * @instance
             */
            GomokuMatchSuccessPush.prototype.my_color = 0;

            /**
             * Creates a new GomokuMatchSuccessPush instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.GomokuMatchSuccessPush
             * @static
             * @param {simplegoactor.client.IGomokuMatchSuccessPush=} [properties] Properties to set
             * @returns {simplegoactor.client.GomokuMatchSuccessPush} GomokuMatchSuccessPush instance
             */
            GomokuMatchSuccessPush.create = function create(properties) {
                return new GomokuMatchSuccessPush(properties);
            };

            /**
             * Encodes the specified GomokuMatchSuccessPush message. Does not implicitly {@link simplegoactor.client.GomokuMatchSuccessPush.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.GomokuMatchSuccessPush
             * @static
             * @param {simplegoactor.client.IGomokuMatchSuccessPush} message GomokuMatchSuccessPush message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuMatchSuccessPush.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int64(message.room_id);
                if (message.my_color != null && Object.hasOwnProperty.call(message, "my_color"))
                    writer.uint32(/* id 2, wireType 0 =*/16).int32(message.my_color);
                return writer;
            };

            /**
             * Encodes the specified GomokuMatchSuccessPush message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuMatchSuccessPush.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.GomokuMatchSuccessPush
             * @static
             * @param {simplegoactor.client.IGomokuMatchSuccessPush} message GomokuMatchSuccessPush message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuMatchSuccessPush.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a GomokuMatchSuccessPush message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.GomokuMatchSuccessPush
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.GomokuMatchSuccessPush} GomokuMatchSuccessPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuMatchSuccessPush.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.GomokuMatchSuccessPush();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.room_id = reader.int64();
                            break;
                        }
                    case 2: {
                            message.my_color = reader.int32();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a GomokuMatchSuccessPush message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.GomokuMatchSuccessPush
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.GomokuMatchSuccessPush} GomokuMatchSuccessPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuMatchSuccessPush.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a GomokuMatchSuccessPush message.
             * @function verify
             * @memberof simplegoactor.client.GomokuMatchSuccessPush
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            GomokuMatchSuccessPush.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    if (!$util.isInteger(message.room_id) && !(message.room_id && $util.isInteger(message.room_id.low) && $util.isInteger(message.room_id.high)))
                        return "room_id: integer|Long expected";
                if (message.my_color != null && Object.hasOwnProperty.call(message, "my_color"))
                    switch (message.my_color) {
                    default:
                        return "my_color: enum value expected";
                    case 0:
                    case 1:
                    case 2:
                        break;
                    }
                return null;
            };

            /**
             * Creates a GomokuMatchSuccessPush message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.GomokuMatchSuccessPush
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.GomokuMatchSuccessPush} GomokuMatchSuccessPush
             */
            GomokuMatchSuccessPush.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.GomokuMatchSuccessPush)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.GomokuMatchSuccessPush: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.GomokuMatchSuccessPush();
                if (object.room_id != null)
                    if ($util.Long)
                        message.room_id = $util.Long.fromValue(object.room_id, false);
                    else if (typeof object.room_id === "string")
                        message.room_id = parseInt(object.room_id, 10);
                    else if (typeof object.room_id === "number")
                        message.room_id = object.room_id;
                    else if (typeof object.room_id === "object")
                        message.room_id = new $util.LongBits(object.room_id.low >>> 0, object.room_id.high >>> 0).toNumber();
                switch (object.my_color) {
                default:
                    if (typeof object.my_color === "number") {
                        message.my_color = object.my_color;
                        break;
                    }
                    break;
                case "GOMOKU_COLOR_NONE":
                case 0:
                    message.my_color = 0;
                    break;
                case "GOMOKU_COLOR_BLACK":
                case 1:
                    message.my_color = 1;
                    break;
                case "GOMOKU_COLOR_WHITE":
                case 2:
                    message.my_color = 2;
                    break;
                }
                return message;
            };

            /**
             * Creates a plain object from a GomokuMatchSuccessPush message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.GomokuMatchSuccessPush
             * @static
             * @param {simplegoactor.client.GomokuMatchSuccessPush} message GomokuMatchSuccessPush
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            GomokuMatchSuccessPush.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults) {
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.room_id = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.room_id = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                    object.my_color = options.enums === String ? "GOMOKU_COLOR_NONE" : 0;
                }
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.room_id = typeof message.room_id === "number" ? BigInt(message.room_id) : $util.Long.fromBits(message.room_id.low >>> 0, message.room_id.high >>> 0, false).toBigInt();
                    else if (typeof message.room_id === "number")
                        object.room_id = options.longs === String ? String(message.room_id) : message.room_id;
                    else
                        object.room_id = options.longs === String ? $util.Long.prototype.toString.call(message.room_id) : options.longs === Number ? new $util.LongBits(message.room_id.low >>> 0, message.room_id.high >>> 0).toNumber() : message.room_id;
                if (message.my_color != null && Object.hasOwnProperty.call(message, "my_color"))
                    object.my_color = options.enums === String ? $root.simplegoactor.client.GomokuColor[message.my_color] === undefined ? message.my_color : $root.simplegoactor.client.GomokuColor[message.my_color] : message.my_color;
                return object;
            };

            /**
             * Converts this GomokuMatchSuccessPush to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.GomokuMatchSuccessPush
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            GomokuMatchSuccessPush.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for GomokuMatchSuccessPush
             * @function getTypeUrl
             * @memberof simplegoactor.client.GomokuMatchSuccessPush
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            GomokuMatchSuccessPush.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.GomokuMatchSuccessPush";
            };

            return GomokuMatchSuccessPush;
        })();

        client.GomokuRoomSnapshotPush = (function() {

            /**
             * Properties of a GomokuRoomSnapshotPush.
             * @memberof simplegoactor.client
             * @interface IGomokuRoomSnapshotPush
             * @property {number|Long|null} [room_id] GomokuRoomSnapshotPush room_id
             * @property {number|null} [board_size] GomokuRoomSnapshotPush board_size
             * @property {Array.<number>|null} [cells] GomokuRoomSnapshotPush cells
             * @property {simplegoactor.client.GomokuColor|null} [current_turn] GomokuRoomSnapshotPush current_turn
             * @property {number|null} [move_count] GomokuRoomSnapshotPush move_count
             * @property {simplegoactor.client.IGomokuMovePoint|null} [last_move] GomokuRoomSnapshotPush last_move
             * @property {simplegoactor.client.IGomokuRoomPlayer|null} [black_player] GomokuRoomSnapshotPush black_player
             * @property {simplegoactor.client.IGomokuRoomPlayer|null} [white_player] GomokuRoomSnapshotPush white_player
             * @property {number|Long|null} [pending_draw_from_id] GomokuRoomSnapshotPush pending_draw_from_id
             * @property {boolean|null} [is_reconnect] GomokuRoomSnapshotPush is_reconnect
             */

            /**
             * Constructs a new GomokuRoomSnapshotPush.
             * @memberof simplegoactor.client
             * @classdesc Represents a GomokuRoomSnapshotPush.
             * @implements IGomokuRoomSnapshotPush
             * @constructor
             * @param {simplegoactor.client.IGomokuRoomSnapshotPush=} [properties] Properties to set
             */
            function GomokuRoomSnapshotPush(properties) {
                this.cells = [];
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * GomokuRoomSnapshotPush room_id.
             * @member {number|Long} room_id
             * @memberof simplegoactor.client.GomokuRoomSnapshotPush
             * @instance
             */
            GomokuRoomSnapshotPush.prototype.room_id = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * GomokuRoomSnapshotPush board_size.
             * @member {number} board_size
             * @memberof simplegoactor.client.GomokuRoomSnapshotPush
             * @instance
             */
            GomokuRoomSnapshotPush.prototype.board_size = 0;

            /**
             * GomokuRoomSnapshotPush cells.
             * @member {Array.<number>} cells
             * @memberof simplegoactor.client.GomokuRoomSnapshotPush
             * @instance
             */
            GomokuRoomSnapshotPush.prototype.cells = $util.emptyArray;

            /**
             * GomokuRoomSnapshotPush current_turn.
             * @member {simplegoactor.client.GomokuColor} current_turn
             * @memberof simplegoactor.client.GomokuRoomSnapshotPush
             * @instance
             */
            GomokuRoomSnapshotPush.prototype.current_turn = 0;

            /**
             * GomokuRoomSnapshotPush move_count.
             * @member {number} move_count
             * @memberof simplegoactor.client.GomokuRoomSnapshotPush
             * @instance
             */
            GomokuRoomSnapshotPush.prototype.move_count = 0;

            /**
             * GomokuRoomSnapshotPush last_move.
             * @member {simplegoactor.client.IGomokuMovePoint|null|undefined} last_move
             * @memberof simplegoactor.client.GomokuRoomSnapshotPush
             * @instance
             */
            GomokuRoomSnapshotPush.prototype.last_move = null;

            /**
             * GomokuRoomSnapshotPush black_player.
             * @member {simplegoactor.client.IGomokuRoomPlayer|null|undefined} black_player
             * @memberof simplegoactor.client.GomokuRoomSnapshotPush
             * @instance
             */
            GomokuRoomSnapshotPush.prototype.black_player = null;

            /**
             * GomokuRoomSnapshotPush white_player.
             * @member {simplegoactor.client.IGomokuRoomPlayer|null|undefined} white_player
             * @memberof simplegoactor.client.GomokuRoomSnapshotPush
             * @instance
             */
            GomokuRoomSnapshotPush.prototype.white_player = null;

            /**
             * GomokuRoomSnapshotPush pending_draw_from_id.
             * @member {number|Long} pending_draw_from_id
             * @memberof simplegoactor.client.GomokuRoomSnapshotPush
             * @instance
             */
            GomokuRoomSnapshotPush.prototype.pending_draw_from_id = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * GomokuRoomSnapshotPush is_reconnect.
             * @member {boolean} is_reconnect
             * @memberof simplegoactor.client.GomokuRoomSnapshotPush
             * @instance
             */
            GomokuRoomSnapshotPush.prototype.is_reconnect = false;

            /**
             * Creates a new GomokuRoomSnapshotPush instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.GomokuRoomSnapshotPush
             * @static
             * @param {simplegoactor.client.IGomokuRoomSnapshotPush=} [properties] Properties to set
             * @returns {simplegoactor.client.GomokuRoomSnapshotPush} GomokuRoomSnapshotPush instance
             */
            GomokuRoomSnapshotPush.create = function create(properties) {
                return new GomokuRoomSnapshotPush(properties);
            };

            /**
             * Encodes the specified GomokuRoomSnapshotPush message. Does not implicitly {@link simplegoactor.client.GomokuRoomSnapshotPush.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.GomokuRoomSnapshotPush
             * @static
             * @param {simplegoactor.client.IGomokuRoomSnapshotPush} message GomokuRoomSnapshotPush message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuRoomSnapshotPush.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int64(message.room_id);
                if (message.board_size != null && Object.hasOwnProperty.call(message, "board_size"))
                    writer.uint32(/* id 2, wireType 0 =*/16).int32(message.board_size);
                if (message.cells != null && message.cells.length) {
                    writer.uint32(/* id 3, wireType 2 =*/26).fork();
                    for (let i = 0; i < message.cells.length; ++i)
                        writer.int32(message.cells[i]);
                    writer.ldelim();
                }
                if (message.current_turn != null && Object.hasOwnProperty.call(message, "current_turn"))
                    writer.uint32(/* id 4, wireType 0 =*/32).int32(message.current_turn);
                if (message.move_count != null && Object.hasOwnProperty.call(message, "move_count"))
                    writer.uint32(/* id 5, wireType 0 =*/40).int32(message.move_count);
                if (message.last_move != null && Object.hasOwnProperty.call(message, "last_move"))
                    $root.simplegoactor.client.GomokuMovePoint.encode(message.last_move, writer.uint32(/* id 6, wireType 2 =*/50).fork(), q + 1).ldelim();
                if (message.black_player != null && Object.hasOwnProperty.call(message, "black_player"))
                    $root.simplegoactor.client.GomokuRoomPlayer.encode(message.black_player, writer.uint32(/* id 7, wireType 2 =*/58).fork(), q + 1).ldelim();
                if (message.white_player != null && Object.hasOwnProperty.call(message, "white_player"))
                    $root.simplegoactor.client.GomokuRoomPlayer.encode(message.white_player, writer.uint32(/* id 8, wireType 2 =*/66).fork(), q + 1).ldelim();
                if (message.pending_draw_from_id != null && Object.hasOwnProperty.call(message, "pending_draw_from_id"))
                    writer.uint32(/* id 9, wireType 0 =*/72).int64(message.pending_draw_from_id);
                if (message.is_reconnect != null && Object.hasOwnProperty.call(message, "is_reconnect"))
                    writer.uint32(/* id 10, wireType 0 =*/80).bool(message.is_reconnect);
                return writer;
            };

            /**
             * Encodes the specified GomokuRoomSnapshotPush message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuRoomSnapshotPush.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.GomokuRoomSnapshotPush
             * @static
             * @param {simplegoactor.client.IGomokuRoomSnapshotPush} message GomokuRoomSnapshotPush message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuRoomSnapshotPush.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a GomokuRoomSnapshotPush message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.GomokuRoomSnapshotPush
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.GomokuRoomSnapshotPush} GomokuRoomSnapshotPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuRoomSnapshotPush.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.GomokuRoomSnapshotPush();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.room_id = reader.int64();
                            break;
                        }
                    case 2: {
                            message.board_size = reader.int32();
                            break;
                        }
                    case 3: {
                            if (!(message.cells && message.cells.length))
                                message.cells = [];
                            if ((tag & 7) === 2) {
                                let end2 = reader.uint32() + reader.pos;
                                if (end2 > reader.len)
                                    throw RangeError("index out of range");
                                reader.len = end2;
                                while (reader.pos < end2)
                                    message.cells.push(reader.int32());
                                if (reader.pos !== end2)
                                    throw RangeError("index out of range");
                                reader.len = end;
                            } else
                                message.cells.push(reader.int32());
                            break;
                        }
                    case 4: {
                            message.current_turn = reader.int32();
                            break;
                        }
                    case 5: {
                            message.move_count = reader.int32();
                            break;
                        }
                    case 6: {
                            message.last_move = $root.simplegoactor.client.GomokuMovePoint.decode(reader, reader.uint32(), undefined, long + 1);
                            break;
                        }
                    case 7: {
                            message.black_player = $root.simplegoactor.client.GomokuRoomPlayer.decode(reader, reader.uint32(), undefined, long + 1);
                            break;
                        }
                    case 8: {
                            message.white_player = $root.simplegoactor.client.GomokuRoomPlayer.decode(reader, reader.uint32(), undefined, long + 1);
                            break;
                        }
                    case 9: {
                            message.pending_draw_from_id = reader.int64();
                            break;
                        }
                    case 10: {
                            message.is_reconnect = reader.bool();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a GomokuRoomSnapshotPush message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.GomokuRoomSnapshotPush
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.GomokuRoomSnapshotPush} GomokuRoomSnapshotPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuRoomSnapshotPush.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a GomokuRoomSnapshotPush message.
             * @function verify
             * @memberof simplegoactor.client.GomokuRoomSnapshotPush
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            GomokuRoomSnapshotPush.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    if (!$util.isInteger(message.room_id) && !(message.room_id && $util.isInteger(message.room_id.low) && $util.isInteger(message.room_id.high)))
                        return "room_id: integer|Long expected";
                if (message.board_size != null && Object.hasOwnProperty.call(message, "board_size"))
                    if (!$util.isInteger(message.board_size))
                        return "board_size: integer expected";
                if (message.cells != null && Object.hasOwnProperty.call(message, "cells")) {
                    if (!Array.isArray(message.cells))
                        return "cells: array expected";
                    for (let i = 0; i < message.cells.length; ++i)
                        if (!$util.isInteger(message.cells[i]))
                            return "cells: integer[] expected";
                }
                if (message.current_turn != null && Object.hasOwnProperty.call(message, "current_turn"))
                    switch (message.current_turn) {
                    default:
                        return "current_turn: enum value expected";
                    case 0:
                    case 1:
                    case 2:
                        break;
                    }
                if (message.move_count != null && Object.hasOwnProperty.call(message, "move_count"))
                    if (!$util.isInteger(message.move_count))
                        return "move_count: integer expected";
                if (message.last_move != null && Object.hasOwnProperty.call(message, "last_move")) {
                    let error = $root.simplegoactor.client.GomokuMovePoint.verify(message.last_move, long + 1);
                    if (error)
                        return "last_move." + error;
                }
                if (message.black_player != null && Object.hasOwnProperty.call(message, "black_player")) {
                    let error = $root.simplegoactor.client.GomokuRoomPlayer.verify(message.black_player, long + 1);
                    if (error)
                        return "black_player." + error;
                }
                if (message.white_player != null && Object.hasOwnProperty.call(message, "white_player")) {
                    let error = $root.simplegoactor.client.GomokuRoomPlayer.verify(message.white_player, long + 1);
                    if (error)
                        return "white_player." + error;
                }
                if (message.pending_draw_from_id != null && Object.hasOwnProperty.call(message, "pending_draw_from_id"))
                    if (!$util.isInteger(message.pending_draw_from_id) && !(message.pending_draw_from_id && $util.isInteger(message.pending_draw_from_id.low) && $util.isInteger(message.pending_draw_from_id.high)))
                        return "pending_draw_from_id: integer|Long expected";
                if (message.is_reconnect != null && Object.hasOwnProperty.call(message, "is_reconnect"))
                    if (typeof message.is_reconnect !== "boolean")
                        return "is_reconnect: boolean expected";
                return null;
            };

            /**
             * Creates a GomokuRoomSnapshotPush message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.GomokuRoomSnapshotPush
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.GomokuRoomSnapshotPush} GomokuRoomSnapshotPush
             */
            GomokuRoomSnapshotPush.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.GomokuRoomSnapshotPush)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.GomokuRoomSnapshotPush: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.GomokuRoomSnapshotPush();
                if (object.room_id != null)
                    if ($util.Long)
                        message.room_id = $util.Long.fromValue(object.room_id, false);
                    else if (typeof object.room_id === "string")
                        message.room_id = parseInt(object.room_id, 10);
                    else if (typeof object.room_id === "number")
                        message.room_id = object.room_id;
                    else if (typeof object.room_id === "object")
                        message.room_id = new $util.LongBits(object.room_id.low >>> 0, object.room_id.high >>> 0).toNumber();
                if (object.board_size != null)
                    message.board_size = object.board_size | 0;
                if (object.cells) {
                    if (!Array.isArray(object.cells))
                        throw TypeError(".simplegoactor.client.GomokuRoomSnapshotPush.cells: array expected");
                    message.cells = [];
                    for (let i = 0; i < object.cells.length; ++i)
                        message.cells[i] = object.cells[i] | 0;
                }
                switch (object.current_turn) {
                default:
                    if (typeof object.current_turn === "number") {
                        message.current_turn = object.current_turn;
                        break;
                    }
                    break;
                case "GOMOKU_COLOR_NONE":
                case 0:
                    message.current_turn = 0;
                    break;
                case "GOMOKU_COLOR_BLACK":
                case 1:
                    message.current_turn = 1;
                    break;
                case "GOMOKU_COLOR_WHITE":
                case 2:
                    message.current_turn = 2;
                    break;
                }
                if (object.move_count != null)
                    message.move_count = object.move_count | 0;
                if (object.last_move != null) {
                    if (!$util.isObject(object.last_move))
                        throw TypeError(".simplegoactor.client.GomokuRoomSnapshotPush.last_move: object expected");
                    message.last_move = $root.simplegoactor.client.GomokuMovePoint.fromObject(object.last_move, long + 1);
                }
                if (object.black_player != null) {
                    if (!$util.isObject(object.black_player))
                        throw TypeError(".simplegoactor.client.GomokuRoomSnapshotPush.black_player: object expected");
                    message.black_player = $root.simplegoactor.client.GomokuRoomPlayer.fromObject(object.black_player, long + 1);
                }
                if (object.white_player != null) {
                    if (!$util.isObject(object.white_player))
                        throw TypeError(".simplegoactor.client.GomokuRoomSnapshotPush.white_player: object expected");
                    message.white_player = $root.simplegoactor.client.GomokuRoomPlayer.fromObject(object.white_player, long + 1);
                }
                if (object.pending_draw_from_id != null)
                    if ($util.Long)
                        message.pending_draw_from_id = $util.Long.fromValue(object.pending_draw_from_id, false);
                    else if (typeof object.pending_draw_from_id === "string")
                        message.pending_draw_from_id = parseInt(object.pending_draw_from_id, 10);
                    else if (typeof object.pending_draw_from_id === "number")
                        message.pending_draw_from_id = object.pending_draw_from_id;
                    else if (typeof object.pending_draw_from_id === "object")
                        message.pending_draw_from_id = new $util.LongBits(object.pending_draw_from_id.low >>> 0, object.pending_draw_from_id.high >>> 0).toNumber();
                if (object.is_reconnect != null)
                    message.is_reconnect = Boolean(object.is_reconnect);
                return message;
            };

            /**
             * Creates a plain object from a GomokuRoomSnapshotPush message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.GomokuRoomSnapshotPush
             * @static
             * @param {simplegoactor.client.GomokuRoomSnapshotPush} message GomokuRoomSnapshotPush
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            GomokuRoomSnapshotPush.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.arrays || options.defaults)
                    object.cells = [];
                if (options.defaults) {
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.room_id = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.room_id = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                    object.board_size = 0;
                    object.current_turn = options.enums === String ? "GOMOKU_COLOR_NONE" : 0;
                    object.move_count = 0;
                    object.last_move = null;
                    object.black_player = null;
                    object.white_player = null;
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.pending_draw_from_id = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.pending_draw_from_id = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                    object.is_reconnect = false;
                }
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.room_id = typeof message.room_id === "number" ? BigInt(message.room_id) : $util.Long.fromBits(message.room_id.low >>> 0, message.room_id.high >>> 0, false).toBigInt();
                    else if (typeof message.room_id === "number")
                        object.room_id = options.longs === String ? String(message.room_id) : message.room_id;
                    else
                        object.room_id = options.longs === String ? $util.Long.prototype.toString.call(message.room_id) : options.longs === Number ? new $util.LongBits(message.room_id.low >>> 0, message.room_id.high >>> 0).toNumber() : message.room_id;
                if (message.board_size != null && Object.hasOwnProperty.call(message, "board_size"))
                    object.board_size = message.board_size;
                if (message.cells && message.cells.length) {
                    object.cells = [];
                    for (let j = 0; j < message.cells.length; ++j)
                        object.cells[j] = message.cells[j];
                }
                if (message.current_turn != null && Object.hasOwnProperty.call(message, "current_turn"))
                    object.current_turn = options.enums === String ? $root.simplegoactor.client.GomokuColor[message.current_turn] === undefined ? message.current_turn : $root.simplegoactor.client.GomokuColor[message.current_turn] : message.current_turn;
                if (message.move_count != null && Object.hasOwnProperty.call(message, "move_count"))
                    object.move_count = message.move_count;
                if (message.last_move != null && Object.hasOwnProperty.call(message, "last_move"))
                    object.last_move = $root.simplegoactor.client.GomokuMovePoint.toObject(message.last_move, options, q + 1);
                if (message.black_player != null && Object.hasOwnProperty.call(message, "black_player"))
                    object.black_player = $root.simplegoactor.client.GomokuRoomPlayer.toObject(message.black_player, options, q + 1);
                if (message.white_player != null && Object.hasOwnProperty.call(message, "white_player"))
                    object.white_player = $root.simplegoactor.client.GomokuRoomPlayer.toObject(message.white_player, options, q + 1);
                if (message.pending_draw_from_id != null && Object.hasOwnProperty.call(message, "pending_draw_from_id"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.pending_draw_from_id = typeof message.pending_draw_from_id === "number" ? BigInt(message.pending_draw_from_id) : $util.Long.fromBits(message.pending_draw_from_id.low >>> 0, message.pending_draw_from_id.high >>> 0, false).toBigInt();
                    else if (typeof message.pending_draw_from_id === "number")
                        object.pending_draw_from_id = options.longs === String ? String(message.pending_draw_from_id) : message.pending_draw_from_id;
                    else
                        object.pending_draw_from_id = options.longs === String ? $util.Long.prototype.toString.call(message.pending_draw_from_id) : options.longs === Number ? new $util.LongBits(message.pending_draw_from_id.low >>> 0, message.pending_draw_from_id.high >>> 0).toNumber() : message.pending_draw_from_id;
                if (message.is_reconnect != null && Object.hasOwnProperty.call(message, "is_reconnect"))
                    object.is_reconnect = message.is_reconnect;
                return object;
            };

            /**
             * Converts this GomokuRoomSnapshotPush to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.GomokuRoomSnapshotPush
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            GomokuRoomSnapshotPush.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for GomokuRoomSnapshotPush
             * @function getTypeUrl
             * @memberof simplegoactor.client.GomokuRoomSnapshotPush
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            GomokuRoomSnapshotPush.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.GomokuRoomSnapshotPush";
            };

            return GomokuRoomSnapshotPush;
        })();

        client.GomokuMovePush = (function() {

            /**
             * Properties of a GomokuMovePush.
             * @memberof simplegoactor.client
             * @interface IGomokuMovePush
             * @property {number|Long|null} [room_id] GomokuMovePush room_id
             * @property {number|Long|null} [player_id] GomokuMovePush player_id
             * @property {simplegoactor.client.GomokuColor|null} [color] GomokuMovePush color
             * @property {number|null} [row] GomokuMovePush row
             * @property {number|null} [col] GomokuMovePush col
             * @property {number|null} [move_count] GomokuMovePush move_count
             * @property {simplegoactor.client.GomokuColor|null} [next_turn] GomokuMovePush next_turn
             */

            /**
             * Constructs a new GomokuMovePush.
             * @memberof simplegoactor.client
             * @classdesc Represents a GomokuMovePush.
             * @implements IGomokuMovePush
             * @constructor
             * @param {simplegoactor.client.IGomokuMovePush=} [properties] Properties to set
             */
            function GomokuMovePush(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * GomokuMovePush room_id.
             * @member {number|Long} room_id
             * @memberof simplegoactor.client.GomokuMovePush
             * @instance
             */
            GomokuMovePush.prototype.room_id = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * GomokuMovePush player_id.
             * @member {number|Long} player_id
             * @memberof simplegoactor.client.GomokuMovePush
             * @instance
             */
            GomokuMovePush.prototype.player_id = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * GomokuMovePush color.
             * @member {simplegoactor.client.GomokuColor} color
             * @memberof simplegoactor.client.GomokuMovePush
             * @instance
             */
            GomokuMovePush.prototype.color = 0;

            /**
             * GomokuMovePush row.
             * @member {number} row
             * @memberof simplegoactor.client.GomokuMovePush
             * @instance
             */
            GomokuMovePush.prototype.row = 0;

            /**
             * GomokuMovePush col.
             * @member {number} col
             * @memberof simplegoactor.client.GomokuMovePush
             * @instance
             */
            GomokuMovePush.prototype.col = 0;

            /**
             * GomokuMovePush move_count.
             * @member {number} move_count
             * @memberof simplegoactor.client.GomokuMovePush
             * @instance
             */
            GomokuMovePush.prototype.move_count = 0;

            /**
             * GomokuMovePush next_turn.
             * @member {simplegoactor.client.GomokuColor} next_turn
             * @memberof simplegoactor.client.GomokuMovePush
             * @instance
             */
            GomokuMovePush.prototype.next_turn = 0;

            /**
             * Creates a new GomokuMovePush instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.GomokuMovePush
             * @static
             * @param {simplegoactor.client.IGomokuMovePush=} [properties] Properties to set
             * @returns {simplegoactor.client.GomokuMovePush} GomokuMovePush instance
             */
            GomokuMovePush.create = function create(properties) {
                return new GomokuMovePush(properties);
            };

            /**
             * Encodes the specified GomokuMovePush message. Does not implicitly {@link simplegoactor.client.GomokuMovePush.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.GomokuMovePush
             * @static
             * @param {simplegoactor.client.IGomokuMovePush} message GomokuMovePush message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuMovePush.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int64(message.room_id);
                if (message.player_id != null && Object.hasOwnProperty.call(message, "player_id"))
                    writer.uint32(/* id 2, wireType 0 =*/16).int64(message.player_id);
                if (message.color != null && Object.hasOwnProperty.call(message, "color"))
                    writer.uint32(/* id 3, wireType 0 =*/24).int32(message.color);
                if (message.row != null && Object.hasOwnProperty.call(message, "row"))
                    writer.uint32(/* id 4, wireType 0 =*/32).int32(message.row);
                if (message.col != null && Object.hasOwnProperty.call(message, "col"))
                    writer.uint32(/* id 5, wireType 0 =*/40).int32(message.col);
                if (message.move_count != null && Object.hasOwnProperty.call(message, "move_count"))
                    writer.uint32(/* id 6, wireType 0 =*/48).int32(message.move_count);
                if (message.next_turn != null && Object.hasOwnProperty.call(message, "next_turn"))
                    writer.uint32(/* id 7, wireType 0 =*/56).int32(message.next_turn);
                return writer;
            };

            /**
             * Encodes the specified GomokuMovePush message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuMovePush.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.GomokuMovePush
             * @static
             * @param {simplegoactor.client.IGomokuMovePush} message GomokuMovePush message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuMovePush.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a GomokuMovePush message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.GomokuMovePush
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.GomokuMovePush} GomokuMovePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuMovePush.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.GomokuMovePush();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.room_id = reader.int64();
                            break;
                        }
                    case 2: {
                            message.player_id = reader.int64();
                            break;
                        }
                    case 3: {
                            message.color = reader.int32();
                            break;
                        }
                    case 4: {
                            message.row = reader.int32();
                            break;
                        }
                    case 5: {
                            message.col = reader.int32();
                            break;
                        }
                    case 6: {
                            message.move_count = reader.int32();
                            break;
                        }
                    case 7: {
                            message.next_turn = reader.int32();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a GomokuMovePush message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.GomokuMovePush
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.GomokuMovePush} GomokuMovePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuMovePush.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a GomokuMovePush message.
             * @function verify
             * @memberof simplegoactor.client.GomokuMovePush
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            GomokuMovePush.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    if (!$util.isInteger(message.room_id) && !(message.room_id && $util.isInteger(message.room_id.low) && $util.isInteger(message.room_id.high)))
                        return "room_id: integer|Long expected";
                if (message.player_id != null && Object.hasOwnProperty.call(message, "player_id"))
                    if (!$util.isInteger(message.player_id) && !(message.player_id && $util.isInteger(message.player_id.low) && $util.isInteger(message.player_id.high)))
                        return "player_id: integer|Long expected";
                if (message.color != null && Object.hasOwnProperty.call(message, "color"))
                    switch (message.color) {
                    default:
                        return "color: enum value expected";
                    case 0:
                    case 1:
                    case 2:
                        break;
                    }
                if (message.row != null && Object.hasOwnProperty.call(message, "row"))
                    if (!$util.isInteger(message.row))
                        return "row: integer expected";
                if (message.col != null && Object.hasOwnProperty.call(message, "col"))
                    if (!$util.isInteger(message.col))
                        return "col: integer expected";
                if (message.move_count != null && Object.hasOwnProperty.call(message, "move_count"))
                    if (!$util.isInteger(message.move_count))
                        return "move_count: integer expected";
                if (message.next_turn != null && Object.hasOwnProperty.call(message, "next_turn"))
                    switch (message.next_turn) {
                    default:
                        return "next_turn: enum value expected";
                    case 0:
                    case 1:
                    case 2:
                        break;
                    }
                return null;
            };

            /**
             * Creates a GomokuMovePush message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.GomokuMovePush
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.GomokuMovePush} GomokuMovePush
             */
            GomokuMovePush.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.GomokuMovePush)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.GomokuMovePush: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.GomokuMovePush();
                if (object.room_id != null)
                    if ($util.Long)
                        message.room_id = $util.Long.fromValue(object.room_id, false);
                    else if (typeof object.room_id === "string")
                        message.room_id = parseInt(object.room_id, 10);
                    else if (typeof object.room_id === "number")
                        message.room_id = object.room_id;
                    else if (typeof object.room_id === "object")
                        message.room_id = new $util.LongBits(object.room_id.low >>> 0, object.room_id.high >>> 0).toNumber();
                if (object.player_id != null)
                    if ($util.Long)
                        message.player_id = $util.Long.fromValue(object.player_id, false);
                    else if (typeof object.player_id === "string")
                        message.player_id = parseInt(object.player_id, 10);
                    else if (typeof object.player_id === "number")
                        message.player_id = object.player_id;
                    else if (typeof object.player_id === "object")
                        message.player_id = new $util.LongBits(object.player_id.low >>> 0, object.player_id.high >>> 0).toNumber();
                switch (object.color) {
                default:
                    if (typeof object.color === "number") {
                        message.color = object.color;
                        break;
                    }
                    break;
                case "GOMOKU_COLOR_NONE":
                case 0:
                    message.color = 0;
                    break;
                case "GOMOKU_COLOR_BLACK":
                case 1:
                    message.color = 1;
                    break;
                case "GOMOKU_COLOR_WHITE":
                case 2:
                    message.color = 2;
                    break;
                }
                if (object.row != null)
                    message.row = object.row | 0;
                if (object.col != null)
                    message.col = object.col | 0;
                if (object.move_count != null)
                    message.move_count = object.move_count | 0;
                switch (object.next_turn) {
                default:
                    if (typeof object.next_turn === "number") {
                        message.next_turn = object.next_turn;
                        break;
                    }
                    break;
                case "GOMOKU_COLOR_NONE":
                case 0:
                    message.next_turn = 0;
                    break;
                case "GOMOKU_COLOR_BLACK":
                case 1:
                    message.next_turn = 1;
                    break;
                case "GOMOKU_COLOR_WHITE":
                case 2:
                    message.next_turn = 2;
                    break;
                }
                return message;
            };

            /**
             * Creates a plain object from a GomokuMovePush message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.GomokuMovePush
             * @static
             * @param {simplegoactor.client.GomokuMovePush} message GomokuMovePush
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            GomokuMovePush.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults) {
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.room_id = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.room_id = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.player_id = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.player_id = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                    object.color = options.enums === String ? "GOMOKU_COLOR_NONE" : 0;
                    object.row = 0;
                    object.col = 0;
                    object.move_count = 0;
                    object.next_turn = options.enums === String ? "GOMOKU_COLOR_NONE" : 0;
                }
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.room_id = typeof message.room_id === "number" ? BigInt(message.room_id) : $util.Long.fromBits(message.room_id.low >>> 0, message.room_id.high >>> 0, false).toBigInt();
                    else if (typeof message.room_id === "number")
                        object.room_id = options.longs === String ? String(message.room_id) : message.room_id;
                    else
                        object.room_id = options.longs === String ? $util.Long.prototype.toString.call(message.room_id) : options.longs === Number ? new $util.LongBits(message.room_id.low >>> 0, message.room_id.high >>> 0).toNumber() : message.room_id;
                if (message.player_id != null && Object.hasOwnProperty.call(message, "player_id"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.player_id = typeof message.player_id === "number" ? BigInt(message.player_id) : $util.Long.fromBits(message.player_id.low >>> 0, message.player_id.high >>> 0, false).toBigInt();
                    else if (typeof message.player_id === "number")
                        object.player_id = options.longs === String ? String(message.player_id) : message.player_id;
                    else
                        object.player_id = options.longs === String ? $util.Long.prototype.toString.call(message.player_id) : options.longs === Number ? new $util.LongBits(message.player_id.low >>> 0, message.player_id.high >>> 0).toNumber() : message.player_id;
                if (message.color != null && Object.hasOwnProperty.call(message, "color"))
                    object.color = options.enums === String ? $root.simplegoactor.client.GomokuColor[message.color] === undefined ? message.color : $root.simplegoactor.client.GomokuColor[message.color] : message.color;
                if (message.row != null && Object.hasOwnProperty.call(message, "row"))
                    object.row = message.row;
                if (message.col != null && Object.hasOwnProperty.call(message, "col"))
                    object.col = message.col;
                if (message.move_count != null && Object.hasOwnProperty.call(message, "move_count"))
                    object.move_count = message.move_count;
                if (message.next_turn != null && Object.hasOwnProperty.call(message, "next_turn"))
                    object.next_turn = options.enums === String ? $root.simplegoactor.client.GomokuColor[message.next_turn] === undefined ? message.next_turn : $root.simplegoactor.client.GomokuColor[message.next_turn] : message.next_turn;
                return object;
            };

            /**
             * Converts this GomokuMovePush to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.GomokuMovePush
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            GomokuMovePush.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for GomokuMovePush
             * @function getTypeUrl
             * @memberof simplegoactor.client.GomokuMovePush
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            GomokuMovePush.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.GomokuMovePush";
            };

            return GomokuMovePush;
        })();

        client.GomokuDrawOfferPush = (function() {

            /**
             * Properties of a GomokuDrawOfferPush.
             * @memberof simplegoactor.client
             * @interface IGomokuDrawOfferPush
             * @property {number|Long|null} [room_id] GomokuDrawOfferPush room_id
             * @property {number|Long|null} [from_player_id] GomokuDrawOfferPush from_player_id
             */

            /**
             * Constructs a new GomokuDrawOfferPush.
             * @memberof simplegoactor.client
             * @classdesc Represents a GomokuDrawOfferPush.
             * @implements IGomokuDrawOfferPush
             * @constructor
             * @param {simplegoactor.client.IGomokuDrawOfferPush=} [properties] Properties to set
             */
            function GomokuDrawOfferPush(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * GomokuDrawOfferPush room_id.
             * @member {number|Long} room_id
             * @memberof simplegoactor.client.GomokuDrawOfferPush
             * @instance
             */
            GomokuDrawOfferPush.prototype.room_id = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * GomokuDrawOfferPush from_player_id.
             * @member {number|Long} from_player_id
             * @memberof simplegoactor.client.GomokuDrawOfferPush
             * @instance
             */
            GomokuDrawOfferPush.prototype.from_player_id = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * Creates a new GomokuDrawOfferPush instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.GomokuDrawOfferPush
             * @static
             * @param {simplegoactor.client.IGomokuDrawOfferPush=} [properties] Properties to set
             * @returns {simplegoactor.client.GomokuDrawOfferPush} GomokuDrawOfferPush instance
             */
            GomokuDrawOfferPush.create = function create(properties) {
                return new GomokuDrawOfferPush(properties);
            };

            /**
             * Encodes the specified GomokuDrawOfferPush message. Does not implicitly {@link simplegoactor.client.GomokuDrawOfferPush.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.GomokuDrawOfferPush
             * @static
             * @param {simplegoactor.client.IGomokuDrawOfferPush} message GomokuDrawOfferPush message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuDrawOfferPush.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int64(message.room_id);
                if (message.from_player_id != null && Object.hasOwnProperty.call(message, "from_player_id"))
                    writer.uint32(/* id 2, wireType 0 =*/16).int64(message.from_player_id);
                return writer;
            };

            /**
             * Encodes the specified GomokuDrawOfferPush message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuDrawOfferPush.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.GomokuDrawOfferPush
             * @static
             * @param {simplegoactor.client.IGomokuDrawOfferPush} message GomokuDrawOfferPush message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuDrawOfferPush.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a GomokuDrawOfferPush message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.GomokuDrawOfferPush
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.GomokuDrawOfferPush} GomokuDrawOfferPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuDrawOfferPush.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.GomokuDrawOfferPush();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.room_id = reader.int64();
                            break;
                        }
                    case 2: {
                            message.from_player_id = reader.int64();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a GomokuDrawOfferPush message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.GomokuDrawOfferPush
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.GomokuDrawOfferPush} GomokuDrawOfferPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuDrawOfferPush.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a GomokuDrawOfferPush message.
             * @function verify
             * @memberof simplegoactor.client.GomokuDrawOfferPush
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            GomokuDrawOfferPush.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    if (!$util.isInteger(message.room_id) && !(message.room_id && $util.isInteger(message.room_id.low) && $util.isInteger(message.room_id.high)))
                        return "room_id: integer|Long expected";
                if (message.from_player_id != null && Object.hasOwnProperty.call(message, "from_player_id"))
                    if (!$util.isInteger(message.from_player_id) && !(message.from_player_id && $util.isInteger(message.from_player_id.low) && $util.isInteger(message.from_player_id.high)))
                        return "from_player_id: integer|Long expected";
                return null;
            };

            /**
             * Creates a GomokuDrawOfferPush message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.GomokuDrawOfferPush
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.GomokuDrawOfferPush} GomokuDrawOfferPush
             */
            GomokuDrawOfferPush.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.GomokuDrawOfferPush)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.GomokuDrawOfferPush: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.GomokuDrawOfferPush();
                if (object.room_id != null)
                    if ($util.Long)
                        message.room_id = $util.Long.fromValue(object.room_id, false);
                    else if (typeof object.room_id === "string")
                        message.room_id = parseInt(object.room_id, 10);
                    else if (typeof object.room_id === "number")
                        message.room_id = object.room_id;
                    else if (typeof object.room_id === "object")
                        message.room_id = new $util.LongBits(object.room_id.low >>> 0, object.room_id.high >>> 0).toNumber();
                if (object.from_player_id != null)
                    if ($util.Long)
                        message.from_player_id = $util.Long.fromValue(object.from_player_id, false);
                    else if (typeof object.from_player_id === "string")
                        message.from_player_id = parseInt(object.from_player_id, 10);
                    else if (typeof object.from_player_id === "number")
                        message.from_player_id = object.from_player_id;
                    else if (typeof object.from_player_id === "object")
                        message.from_player_id = new $util.LongBits(object.from_player_id.low >>> 0, object.from_player_id.high >>> 0).toNumber();
                return message;
            };

            /**
             * Creates a plain object from a GomokuDrawOfferPush message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.GomokuDrawOfferPush
             * @static
             * @param {simplegoactor.client.GomokuDrawOfferPush} message GomokuDrawOfferPush
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            GomokuDrawOfferPush.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults) {
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.room_id = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.room_id = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.from_player_id = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.from_player_id = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                }
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.room_id = typeof message.room_id === "number" ? BigInt(message.room_id) : $util.Long.fromBits(message.room_id.low >>> 0, message.room_id.high >>> 0, false).toBigInt();
                    else if (typeof message.room_id === "number")
                        object.room_id = options.longs === String ? String(message.room_id) : message.room_id;
                    else
                        object.room_id = options.longs === String ? $util.Long.prototype.toString.call(message.room_id) : options.longs === Number ? new $util.LongBits(message.room_id.low >>> 0, message.room_id.high >>> 0).toNumber() : message.room_id;
                if (message.from_player_id != null && Object.hasOwnProperty.call(message, "from_player_id"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.from_player_id = typeof message.from_player_id === "number" ? BigInt(message.from_player_id) : $util.Long.fromBits(message.from_player_id.low >>> 0, message.from_player_id.high >>> 0, false).toBigInt();
                    else if (typeof message.from_player_id === "number")
                        object.from_player_id = options.longs === String ? String(message.from_player_id) : message.from_player_id;
                    else
                        object.from_player_id = options.longs === String ? $util.Long.prototype.toString.call(message.from_player_id) : options.longs === Number ? new $util.LongBits(message.from_player_id.low >>> 0, message.from_player_id.high >>> 0).toNumber() : message.from_player_id;
                return object;
            };

            /**
             * Converts this GomokuDrawOfferPush to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.GomokuDrawOfferPush
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            GomokuDrawOfferPush.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for GomokuDrawOfferPush
             * @function getTypeUrl
             * @memberof simplegoactor.client.GomokuDrawOfferPush
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            GomokuDrawOfferPush.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.GomokuDrawOfferPush";
            };

            return GomokuDrawOfferPush;
        })();

        client.GomokuDrawResultPush = (function() {

            /**
             * Properties of a GomokuDrawResultPush.
             * @memberof simplegoactor.client
             * @interface IGomokuDrawResultPush
             * @property {number|Long|null} [room_id] GomokuDrawResultPush room_id
             * @property {number|Long|null} [from_player_id] GomokuDrawResultPush from_player_id
             * @property {number|Long|null} [resp_player_id] GomokuDrawResultPush resp_player_id
             * @property {boolean|null} [accepted] GomokuDrawResultPush accepted
             */

            /**
             * Constructs a new GomokuDrawResultPush.
             * @memberof simplegoactor.client
             * @classdesc Represents a GomokuDrawResultPush.
             * @implements IGomokuDrawResultPush
             * @constructor
             * @param {simplegoactor.client.IGomokuDrawResultPush=} [properties] Properties to set
             */
            function GomokuDrawResultPush(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * GomokuDrawResultPush room_id.
             * @member {number|Long} room_id
             * @memberof simplegoactor.client.GomokuDrawResultPush
             * @instance
             */
            GomokuDrawResultPush.prototype.room_id = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * GomokuDrawResultPush from_player_id.
             * @member {number|Long} from_player_id
             * @memberof simplegoactor.client.GomokuDrawResultPush
             * @instance
             */
            GomokuDrawResultPush.prototype.from_player_id = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * GomokuDrawResultPush resp_player_id.
             * @member {number|Long} resp_player_id
             * @memberof simplegoactor.client.GomokuDrawResultPush
             * @instance
             */
            GomokuDrawResultPush.prototype.resp_player_id = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * GomokuDrawResultPush accepted.
             * @member {boolean} accepted
             * @memberof simplegoactor.client.GomokuDrawResultPush
             * @instance
             */
            GomokuDrawResultPush.prototype.accepted = false;

            /**
             * Creates a new GomokuDrawResultPush instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.GomokuDrawResultPush
             * @static
             * @param {simplegoactor.client.IGomokuDrawResultPush=} [properties] Properties to set
             * @returns {simplegoactor.client.GomokuDrawResultPush} GomokuDrawResultPush instance
             */
            GomokuDrawResultPush.create = function create(properties) {
                return new GomokuDrawResultPush(properties);
            };

            /**
             * Encodes the specified GomokuDrawResultPush message. Does not implicitly {@link simplegoactor.client.GomokuDrawResultPush.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.GomokuDrawResultPush
             * @static
             * @param {simplegoactor.client.IGomokuDrawResultPush} message GomokuDrawResultPush message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuDrawResultPush.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int64(message.room_id);
                if (message.from_player_id != null && Object.hasOwnProperty.call(message, "from_player_id"))
                    writer.uint32(/* id 2, wireType 0 =*/16).int64(message.from_player_id);
                if (message.resp_player_id != null && Object.hasOwnProperty.call(message, "resp_player_id"))
                    writer.uint32(/* id 3, wireType 0 =*/24).int64(message.resp_player_id);
                if (message.accepted != null && Object.hasOwnProperty.call(message, "accepted"))
                    writer.uint32(/* id 4, wireType 0 =*/32).bool(message.accepted);
                return writer;
            };

            /**
             * Encodes the specified GomokuDrawResultPush message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuDrawResultPush.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.GomokuDrawResultPush
             * @static
             * @param {simplegoactor.client.IGomokuDrawResultPush} message GomokuDrawResultPush message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuDrawResultPush.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a GomokuDrawResultPush message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.GomokuDrawResultPush
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.GomokuDrawResultPush} GomokuDrawResultPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuDrawResultPush.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.GomokuDrawResultPush();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.room_id = reader.int64();
                            break;
                        }
                    case 2: {
                            message.from_player_id = reader.int64();
                            break;
                        }
                    case 3: {
                            message.resp_player_id = reader.int64();
                            break;
                        }
                    case 4: {
                            message.accepted = reader.bool();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a GomokuDrawResultPush message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.GomokuDrawResultPush
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.GomokuDrawResultPush} GomokuDrawResultPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuDrawResultPush.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a GomokuDrawResultPush message.
             * @function verify
             * @memberof simplegoactor.client.GomokuDrawResultPush
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            GomokuDrawResultPush.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    if (!$util.isInteger(message.room_id) && !(message.room_id && $util.isInteger(message.room_id.low) && $util.isInteger(message.room_id.high)))
                        return "room_id: integer|Long expected";
                if (message.from_player_id != null && Object.hasOwnProperty.call(message, "from_player_id"))
                    if (!$util.isInteger(message.from_player_id) && !(message.from_player_id && $util.isInteger(message.from_player_id.low) && $util.isInteger(message.from_player_id.high)))
                        return "from_player_id: integer|Long expected";
                if (message.resp_player_id != null && Object.hasOwnProperty.call(message, "resp_player_id"))
                    if (!$util.isInteger(message.resp_player_id) && !(message.resp_player_id && $util.isInteger(message.resp_player_id.low) && $util.isInteger(message.resp_player_id.high)))
                        return "resp_player_id: integer|Long expected";
                if (message.accepted != null && Object.hasOwnProperty.call(message, "accepted"))
                    if (typeof message.accepted !== "boolean")
                        return "accepted: boolean expected";
                return null;
            };

            /**
             * Creates a GomokuDrawResultPush message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.GomokuDrawResultPush
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.GomokuDrawResultPush} GomokuDrawResultPush
             */
            GomokuDrawResultPush.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.GomokuDrawResultPush)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.GomokuDrawResultPush: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.GomokuDrawResultPush();
                if (object.room_id != null)
                    if ($util.Long)
                        message.room_id = $util.Long.fromValue(object.room_id, false);
                    else if (typeof object.room_id === "string")
                        message.room_id = parseInt(object.room_id, 10);
                    else if (typeof object.room_id === "number")
                        message.room_id = object.room_id;
                    else if (typeof object.room_id === "object")
                        message.room_id = new $util.LongBits(object.room_id.low >>> 0, object.room_id.high >>> 0).toNumber();
                if (object.from_player_id != null)
                    if ($util.Long)
                        message.from_player_id = $util.Long.fromValue(object.from_player_id, false);
                    else if (typeof object.from_player_id === "string")
                        message.from_player_id = parseInt(object.from_player_id, 10);
                    else if (typeof object.from_player_id === "number")
                        message.from_player_id = object.from_player_id;
                    else if (typeof object.from_player_id === "object")
                        message.from_player_id = new $util.LongBits(object.from_player_id.low >>> 0, object.from_player_id.high >>> 0).toNumber();
                if (object.resp_player_id != null)
                    if ($util.Long)
                        message.resp_player_id = $util.Long.fromValue(object.resp_player_id, false);
                    else if (typeof object.resp_player_id === "string")
                        message.resp_player_id = parseInt(object.resp_player_id, 10);
                    else if (typeof object.resp_player_id === "number")
                        message.resp_player_id = object.resp_player_id;
                    else if (typeof object.resp_player_id === "object")
                        message.resp_player_id = new $util.LongBits(object.resp_player_id.low >>> 0, object.resp_player_id.high >>> 0).toNumber();
                if (object.accepted != null)
                    message.accepted = Boolean(object.accepted);
                return message;
            };

            /**
             * Creates a plain object from a GomokuDrawResultPush message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.GomokuDrawResultPush
             * @static
             * @param {simplegoactor.client.GomokuDrawResultPush} message GomokuDrawResultPush
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            GomokuDrawResultPush.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults) {
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.room_id = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.room_id = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.from_player_id = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.from_player_id = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.resp_player_id = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.resp_player_id = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                    object.accepted = false;
                }
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.room_id = typeof message.room_id === "number" ? BigInt(message.room_id) : $util.Long.fromBits(message.room_id.low >>> 0, message.room_id.high >>> 0, false).toBigInt();
                    else if (typeof message.room_id === "number")
                        object.room_id = options.longs === String ? String(message.room_id) : message.room_id;
                    else
                        object.room_id = options.longs === String ? $util.Long.prototype.toString.call(message.room_id) : options.longs === Number ? new $util.LongBits(message.room_id.low >>> 0, message.room_id.high >>> 0).toNumber() : message.room_id;
                if (message.from_player_id != null && Object.hasOwnProperty.call(message, "from_player_id"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.from_player_id = typeof message.from_player_id === "number" ? BigInt(message.from_player_id) : $util.Long.fromBits(message.from_player_id.low >>> 0, message.from_player_id.high >>> 0, false).toBigInt();
                    else if (typeof message.from_player_id === "number")
                        object.from_player_id = options.longs === String ? String(message.from_player_id) : message.from_player_id;
                    else
                        object.from_player_id = options.longs === String ? $util.Long.prototype.toString.call(message.from_player_id) : options.longs === Number ? new $util.LongBits(message.from_player_id.low >>> 0, message.from_player_id.high >>> 0).toNumber() : message.from_player_id;
                if (message.resp_player_id != null && Object.hasOwnProperty.call(message, "resp_player_id"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.resp_player_id = typeof message.resp_player_id === "number" ? BigInt(message.resp_player_id) : $util.Long.fromBits(message.resp_player_id.low >>> 0, message.resp_player_id.high >>> 0, false).toBigInt();
                    else if (typeof message.resp_player_id === "number")
                        object.resp_player_id = options.longs === String ? String(message.resp_player_id) : message.resp_player_id;
                    else
                        object.resp_player_id = options.longs === String ? $util.Long.prototype.toString.call(message.resp_player_id) : options.longs === Number ? new $util.LongBits(message.resp_player_id.low >>> 0, message.resp_player_id.high >>> 0).toNumber() : message.resp_player_id;
                if (message.accepted != null && Object.hasOwnProperty.call(message, "accepted"))
                    object.accepted = message.accepted;
                return object;
            };

            /**
             * Converts this GomokuDrawResultPush to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.GomokuDrawResultPush
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            GomokuDrawResultPush.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for GomokuDrawResultPush
             * @function getTypeUrl
             * @memberof simplegoactor.client.GomokuDrawResultPush
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            GomokuDrawResultPush.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.GomokuDrawResultPush";
            };

            return GomokuDrawResultPush;
        })();

        client.GomokuPlayerStatusPush = (function() {

            /**
             * Properties of a GomokuPlayerStatusPush.
             * @memberof simplegoactor.client
             * @interface IGomokuPlayerStatusPush
             * @property {number|Long|null} [room_id] GomokuPlayerStatusPush room_id
             * @property {number|Long|null} [player_id] GomokuPlayerStatusPush player_id
             * @property {boolean|null} [online] GomokuPlayerStatusPush online
             */

            /**
             * Constructs a new GomokuPlayerStatusPush.
             * @memberof simplegoactor.client
             * @classdesc Represents a GomokuPlayerStatusPush.
             * @implements IGomokuPlayerStatusPush
             * @constructor
             * @param {simplegoactor.client.IGomokuPlayerStatusPush=} [properties] Properties to set
             */
            function GomokuPlayerStatusPush(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * GomokuPlayerStatusPush room_id.
             * @member {number|Long} room_id
             * @memberof simplegoactor.client.GomokuPlayerStatusPush
             * @instance
             */
            GomokuPlayerStatusPush.prototype.room_id = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * GomokuPlayerStatusPush player_id.
             * @member {number|Long} player_id
             * @memberof simplegoactor.client.GomokuPlayerStatusPush
             * @instance
             */
            GomokuPlayerStatusPush.prototype.player_id = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * GomokuPlayerStatusPush online.
             * @member {boolean} online
             * @memberof simplegoactor.client.GomokuPlayerStatusPush
             * @instance
             */
            GomokuPlayerStatusPush.prototype.online = false;

            /**
             * Creates a new GomokuPlayerStatusPush instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.GomokuPlayerStatusPush
             * @static
             * @param {simplegoactor.client.IGomokuPlayerStatusPush=} [properties] Properties to set
             * @returns {simplegoactor.client.GomokuPlayerStatusPush} GomokuPlayerStatusPush instance
             */
            GomokuPlayerStatusPush.create = function create(properties) {
                return new GomokuPlayerStatusPush(properties);
            };

            /**
             * Encodes the specified GomokuPlayerStatusPush message. Does not implicitly {@link simplegoactor.client.GomokuPlayerStatusPush.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.GomokuPlayerStatusPush
             * @static
             * @param {simplegoactor.client.IGomokuPlayerStatusPush} message GomokuPlayerStatusPush message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuPlayerStatusPush.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int64(message.room_id);
                if (message.player_id != null && Object.hasOwnProperty.call(message, "player_id"))
                    writer.uint32(/* id 2, wireType 0 =*/16).int64(message.player_id);
                if (message.online != null && Object.hasOwnProperty.call(message, "online"))
                    writer.uint32(/* id 3, wireType 0 =*/24).bool(message.online);
                return writer;
            };

            /**
             * Encodes the specified GomokuPlayerStatusPush message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuPlayerStatusPush.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.GomokuPlayerStatusPush
             * @static
             * @param {simplegoactor.client.IGomokuPlayerStatusPush} message GomokuPlayerStatusPush message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuPlayerStatusPush.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a GomokuPlayerStatusPush message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.GomokuPlayerStatusPush
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.GomokuPlayerStatusPush} GomokuPlayerStatusPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuPlayerStatusPush.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.GomokuPlayerStatusPush();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.room_id = reader.int64();
                            break;
                        }
                    case 2: {
                            message.player_id = reader.int64();
                            break;
                        }
                    case 3: {
                            message.online = reader.bool();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a GomokuPlayerStatusPush message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.GomokuPlayerStatusPush
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.GomokuPlayerStatusPush} GomokuPlayerStatusPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuPlayerStatusPush.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a GomokuPlayerStatusPush message.
             * @function verify
             * @memberof simplegoactor.client.GomokuPlayerStatusPush
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            GomokuPlayerStatusPush.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    if (!$util.isInteger(message.room_id) && !(message.room_id && $util.isInteger(message.room_id.low) && $util.isInteger(message.room_id.high)))
                        return "room_id: integer|Long expected";
                if (message.player_id != null && Object.hasOwnProperty.call(message, "player_id"))
                    if (!$util.isInteger(message.player_id) && !(message.player_id && $util.isInteger(message.player_id.low) && $util.isInteger(message.player_id.high)))
                        return "player_id: integer|Long expected";
                if (message.online != null && Object.hasOwnProperty.call(message, "online"))
                    if (typeof message.online !== "boolean")
                        return "online: boolean expected";
                return null;
            };

            /**
             * Creates a GomokuPlayerStatusPush message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.GomokuPlayerStatusPush
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.GomokuPlayerStatusPush} GomokuPlayerStatusPush
             */
            GomokuPlayerStatusPush.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.GomokuPlayerStatusPush)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.GomokuPlayerStatusPush: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.GomokuPlayerStatusPush();
                if (object.room_id != null)
                    if ($util.Long)
                        message.room_id = $util.Long.fromValue(object.room_id, false);
                    else if (typeof object.room_id === "string")
                        message.room_id = parseInt(object.room_id, 10);
                    else if (typeof object.room_id === "number")
                        message.room_id = object.room_id;
                    else if (typeof object.room_id === "object")
                        message.room_id = new $util.LongBits(object.room_id.low >>> 0, object.room_id.high >>> 0).toNumber();
                if (object.player_id != null)
                    if ($util.Long)
                        message.player_id = $util.Long.fromValue(object.player_id, false);
                    else if (typeof object.player_id === "string")
                        message.player_id = parseInt(object.player_id, 10);
                    else if (typeof object.player_id === "number")
                        message.player_id = object.player_id;
                    else if (typeof object.player_id === "object")
                        message.player_id = new $util.LongBits(object.player_id.low >>> 0, object.player_id.high >>> 0).toNumber();
                if (object.online != null)
                    message.online = Boolean(object.online);
                return message;
            };

            /**
             * Creates a plain object from a GomokuPlayerStatusPush message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.GomokuPlayerStatusPush
             * @static
             * @param {simplegoactor.client.GomokuPlayerStatusPush} message GomokuPlayerStatusPush
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            GomokuPlayerStatusPush.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults) {
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.room_id = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.room_id = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.player_id = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.player_id = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                    object.online = false;
                }
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.room_id = typeof message.room_id === "number" ? BigInt(message.room_id) : $util.Long.fromBits(message.room_id.low >>> 0, message.room_id.high >>> 0, false).toBigInt();
                    else if (typeof message.room_id === "number")
                        object.room_id = options.longs === String ? String(message.room_id) : message.room_id;
                    else
                        object.room_id = options.longs === String ? $util.Long.prototype.toString.call(message.room_id) : options.longs === Number ? new $util.LongBits(message.room_id.low >>> 0, message.room_id.high >>> 0).toNumber() : message.room_id;
                if (message.player_id != null && Object.hasOwnProperty.call(message, "player_id"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.player_id = typeof message.player_id === "number" ? BigInt(message.player_id) : $util.Long.fromBits(message.player_id.low >>> 0, message.player_id.high >>> 0, false).toBigInt();
                    else if (typeof message.player_id === "number")
                        object.player_id = options.longs === String ? String(message.player_id) : message.player_id;
                    else
                        object.player_id = options.longs === String ? $util.Long.prototype.toString.call(message.player_id) : options.longs === Number ? new $util.LongBits(message.player_id.low >>> 0, message.player_id.high >>> 0).toNumber() : message.player_id;
                if (message.online != null && Object.hasOwnProperty.call(message, "online"))
                    object.online = message.online;
                return object;
            };

            /**
             * Converts this GomokuPlayerStatusPush to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.GomokuPlayerStatusPush
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            GomokuPlayerStatusPush.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for GomokuPlayerStatusPush
             * @function getTypeUrl
             * @memberof simplegoactor.client.GomokuPlayerStatusPush
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            GomokuPlayerStatusPush.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.GomokuPlayerStatusPush";
            };

            return GomokuPlayerStatusPush;
        })();

        client.GomokuGameOverPush = (function() {

            /**
             * Properties of a GomokuGameOverPush.
             * @memberof simplegoactor.client
             * @interface IGomokuGameOverPush
             * @property {number|Long|null} [room_id] GomokuGameOverPush room_id
             * @property {simplegoactor.client.GomokuEndReason|null} [reason] GomokuGameOverPush reason
             * @property {simplegoactor.client.GomokuColor|null} [winner_color] GomokuGameOverPush winner_color
             * @property {number|Long|null} [winner_player_id] GomokuGameOverPush winner_player_id
             * @property {Array.<simplegoactor.client.IGomokuMovePoint>|null} [winning_line] GomokuGameOverPush winning_line
             * @property {number|null} [my_score_delta] GomokuGameOverPush my_score_delta
             * @property {number|null} [my_new_score] GomokuGameOverPush my_new_score
             * @property {number|Long|null} [my_beans] GomokuGameOverPush my_beans
             */

            /**
             * Constructs a new GomokuGameOverPush.
             * @memberof simplegoactor.client
             * @classdesc Represents a GomokuGameOverPush.
             * @implements IGomokuGameOverPush
             * @constructor
             * @param {simplegoactor.client.IGomokuGameOverPush=} [properties] Properties to set
             */
            function GomokuGameOverPush(properties) {
                this.winning_line = [];
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * GomokuGameOverPush room_id.
             * @member {number|Long} room_id
             * @memberof simplegoactor.client.GomokuGameOverPush
             * @instance
             */
            GomokuGameOverPush.prototype.room_id = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * GomokuGameOverPush reason.
             * @member {simplegoactor.client.GomokuEndReason} reason
             * @memberof simplegoactor.client.GomokuGameOverPush
             * @instance
             */
            GomokuGameOverPush.prototype.reason = 0;

            /**
             * GomokuGameOverPush winner_color.
             * @member {simplegoactor.client.GomokuColor} winner_color
             * @memberof simplegoactor.client.GomokuGameOverPush
             * @instance
             */
            GomokuGameOverPush.prototype.winner_color = 0;

            /**
             * GomokuGameOverPush winner_player_id.
             * @member {number|Long} winner_player_id
             * @memberof simplegoactor.client.GomokuGameOverPush
             * @instance
             */
            GomokuGameOverPush.prototype.winner_player_id = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * GomokuGameOverPush winning_line.
             * @member {Array.<simplegoactor.client.IGomokuMovePoint>} winning_line
             * @memberof simplegoactor.client.GomokuGameOverPush
             * @instance
             */
            GomokuGameOverPush.prototype.winning_line = $util.emptyArray;

            /**
             * GomokuGameOverPush my_score_delta.
             * @member {number} my_score_delta
             * @memberof simplegoactor.client.GomokuGameOverPush
             * @instance
             */
            GomokuGameOverPush.prototype.my_score_delta = 0;

            /**
             * GomokuGameOverPush my_new_score.
             * @member {number} my_new_score
             * @memberof simplegoactor.client.GomokuGameOverPush
             * @instance
             */
            GomokuGameOverPush.prototype.my_new_score = 0;

            /**
             * GomokuGameOverPush my_beans.
             * @member {number|Long} my_beans
             * @memberof simplegoactor.client.GomokuGameOverPush
             * @instance
             */
            GomokuGameOverPush.prototype.my_beans = $util.Long ? $util.Long.fromBits(0,0,false) : 0;

            /**
             * Creates a new GomokuGameOverPush instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.GomokuGameOverPush
             * @static
             * @param {simplegoactor.client.IGomokuGameOverPush=} [properties] Properties to set
             * @returns {simplegoactor.client.GomokuGameOverPush} GomokuGameOverPush instance
             */
            GomokuGameOverPush.create = function create(properties) {
                return new GomokuGameOverPush(properties);
            };

            /**
             * Encodes the specified GomokuGameOverPush message. Does not implicitly {@link simplegoactor.client.GomokuGameOverPush.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.GomokuGameOverPush
             * @static
             * @param {simplegoactor.client.IGomokuGameOverPush} message GomokuGameOverPush message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuGameOverPush.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int64(message.room_id);
                if (message.reason != null && Object.hasOwnProperty.call(message, "reason"))
                    writer.uint32(/* id 2, wireType 0 =*/16).int32(message.reason);
                if (message.winner_color != null && Object.hasOwnProperty.call(message, "winner_color"))
                    writer.uint32(/* id 3, wireType 0 =*/24).int32(message.winner_color);
                if (message.winner_player_id != null && Object.hasOwnProperty.call(message, "winner_player_id"))
                    writer.uint32(/* id 4, wireType 0 =*/32).int64(message.winner_player_id);
                if (message.winning_line != null && message.winning_line.length)
                    for (let i = 0; i < message.winning_line.length; ++i)
                        $root.simplegoactor.client.GomokuMovePoint.encode(message.winning_line[i], writer.uint32(/* id 5, wireType 2 =*/42).fork(), q + 1).ldelim();
                if (message.my_score_delta != null && Object.hasOwnProperty.call(message, "my_score_delta"))
                    writer.uint32(/* id 6, wireType 0 =*/48).int32(message.my_score_delta);
                if (message.my_new_score != null && Object.hasOwnProperty.call(message, "my_new_score"))
                    writer.uint32(/* id 7, wireType 0 =*/56).int32(message.my_new_score);
                if (message.my_beans != null && Object.hasOwnProperty.call(message, "my_beans"))
                    writer.uint32(/* id 8, wireType 0 =*/64).int64(message.my_beans);
                return writer;
            };

            /**
             * Encodes the specified GomokuGameOverPush message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuGameOverPush.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.GomokuGameOverPush
             * @static
             * @param {simplegoactor.client.IGomokuGameOverPush} message GomokuGameOverPush message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuGameOverPush.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a GomokuGameOverPush message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.GomokuGameOverPush
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.GomokuGameOverPush} GomokuGameOverPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuGameOverPush.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.GomokuGameOverPush();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.room_id = reader.int64();
                            break;
                        }
                    case 2: {
                            message.reason = reader.int32();
                            break;
                        }
                    case 3: {
                            message.winner_color = reader.int32();
                            break;
                        }
                    case 4: {
                            message.winner_player_id = reader.int64();
                            break;
                        }
                    case 5: {
                            if (!(message.winning_line && message.winning_line.length))
                                message.winning_line = [];
                            message.winning_line.push($root.simplegoactor.client.GomokuMovePoint.decode(reader, reader.uint32(), undefined, long + 1));
                            break;
                        }
                    case 6: {
                            message.my_score_delta = reader.int32();
                            break;
                        }
                    case 7: {
                            message.my_new_score = reader.int32();
                            break;
                        }
                    case 8: {
                            message.my_beans = reader.int64();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a GomokuGameOverPush message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.GomokuGameOverPush
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.GomokuGameOverPush} GomokuGameOverPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuGameOverPush.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a GomokuGameOverPush message.
             * @function verify
             * @memberof simplegoactor.client.GomokuGameOverPush
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            GomokuGameOverPush.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    if (!$util.isInteger(message.room_id) && !(message.room_id && $util.isInteger(message.room_id.low) && $util.isInteger(message.room_id.high)))
                        return "room_id: integer|Long expected";
                if (message.reason != null && Object.hasOwnProperty.call(message, "reason"))
                    switch (message.reason) {
                    default:
                        return "reason: enum value expected";
                    case 0:
                    case 1:
                    case 2:
                    case 3:
                    case 4:
                        break;
                    }
                if (message.winner_color != null && Object.hasOwnProperty.call(message, "winner_color"))
                    switch (message.winner_color) {
                    default:
                        return "winner_color: enum value expected";
                    case 0:
                    case 1:
                    case 2:
                        break;
                    }
                if (message.winner_player_id != null && Object.hasOwnProperty.call(message, "winner_player_id"))
                    if (!$util.isInteger(message.winner_player_id) && !(message.winner_player_id && $util.isInteger(message.winner_player_id.low) && $util.isInteger(message.winner_player_id.high)))
                        return "winner_player_id: integer|Long expected";
                if (message.winning_line != null && Object.hasOwnProperty.call(message, "winning_line")) {
                    if (!Array.isArray(message.winning_line))
                        return "winning_line: array expected";
                    for (let i = 0; i < message.winning_line.length; ++i) {
                        let error = $root.simplegoactor.client.GomokuMovePoint.verify(message.winning_line[i], long + 1);
                        if (error)
                            return "winning_line." + error;
                    }
                }
                if (message.my_score_delta != null && Object.hasOwnProperty.call(message, "my_score_delta"))
                    if (!$util.isInteger(message.my_score_delta))
                        return "my_score_delta: integer expected";
                if (message.my_new_score != null && Object.hasOwnProperty.call(message, "my_new_score"))
                    if (!$util.isInteger(message.my_new_score))
                        return "my_new_score: integer expected";
                if (message.my_beans != null && Object.hasOwnProperty.call(message, "my_beans"))
                    if (!$util.isInteger(message.my_beans) && !(message.my_beans && $util.isInteger(message.my_beans.low) && $util.isInteger(message.my_beans.high)))
                        return "my_beans: integer|Long expected";
                return null;
            };

            /**
             * Creates a GomokuGameOverPush message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.GomokuGameOverPush
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.GomokuGameOverPush} GomokuGameOverPush
             */
            GomokuGameOverPush.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.GomokuGameOverPush)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.GomokuGameOverPush: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.GomokuGameOverPush();
                if (object.room_id != null)
                    if ($util.Long)
                        message.room_id = $util.Long.fromValue(object.room_id, false);
                    else if (typeof object.room_id === "string")
                        message.room_id = parseInt(object.room_id, 10);
                    else if (typeof object.room_id === "number")
                        message.room_id = object.room_id;
                    else if (typeof object.room_id === "object")
                        message.room_id = new $util.LongBits(object.room_id.low >>> 0, object.room_id.high >>> 0).toNumber();
                switch (object.reason) {
                default:
                    if (typeof object.reason === "number") {
                        message.reason = object.reason;
                        break;
                    }
                    break;
                case "GOMOKU_END_NONE":
                case 0:
                    message.reason = 0;
                    break;
                case "GOMOKU_END_FIVE_IN_ROW":
                case 1:
                    message.reason = 1;
                    break;
                case "GOMOKU_END_RESIGN":
                case 2:
                    message.reason = 2;
                    break;
                case "GOMOKU_END_DRAW_AGREED":
                case 3:
                    message.reason = 3;
                    break;
                case "GOMOKU_END_BOARD_FULL":
                case 4:
                    message.reason = 4;
                    break;
                }
                switch (object.winner_color) {
                default:
                    if (typeof object.winner_color === "number") {
                        message.winner_color = object.winner_color;
                        break;
                    }
                    break;
                case "GOMOKU_COLOR_NONE":
                case 0:
                    message.winner_color = 0;
                    break;
                case "GOMOKU_COLOR_BLACK":
                case 1:
                    message.winner_color = 1;
                    break;
                case "GOMOKU_COLOR_WHITE":
                case 2:
                    message.winner_color = 2;
                    break;
                }
                if (object.winner_player_id != null)
                    if ($util.Long)
                        message.winner_player_id = $util.Long.fromValue(object.winner_player_id, false);
                    else if (typeof object.winner_player_id === "string")
                        message.winner_player_id = parseInt(object.winner_player_id, 10);
                    else if (typeof object.winner_player_id === "number")
                        message.winner_player_id = object.winner_player_id;
                    else if (typeof object.winner_player_id === "object")
                        message.winner_player_id = new $util.LongBits(object.winner_player_id.low >>> 0, object.winner_player_id.high >>> 0).toNumber();
                if (object.winning_line) {
                    if (!Array.isArray(object.winning_line))
                        throw TypeError(".simplegoactor.client.GomokuGameOverPush.winning_line: array expected");
                    message.winning_line = [];
                    for (let i = 0; i < object.winning_line.length; ++i) {
                        if (!$util.isObject(object.winning_line[i]))
                            throw TypeError(".simplegoactor.client.GomokuGameOverPush.winning_line: object expected");
                        message.winning_line[i] = $root.simplegoactor.client.GomokuMovePoint.fromObject(object.winning_line[i], long + 1);
                    }
                }
                if (object.my_score_delta != null)
                    message.my_score_delta = object.my_score_delta | 0;
                if (object.my_new_score != null)
                    message.my_new_score = object.my_new_score | 0;
                if (object.my_beans != null)
                    if ($util.Long)
                        message.my_beans = $util.Long.fromValue(object.my_beans, false);
                    else if (typeof object.my_beans === "string")
                        message.my_beans = parseInt(object.my_beans, 10);
                    else if (typeof object.my_beans === "number")
                        message.my_beans = object.my_beans;
                    else if (typeof object.my_beans === "object")
                        message.my_beans = new $util.LongBits(object.my_beans.low >>> 0, object.my_beans.high >>> 0).toNumber();
                return message;
            };

            /**
             * Creates a plain object from a GomokuGameOverPush message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.GomokuGameOverPush
             * @static
             * @param {simplegoactor.client.GomokuGameOverPush} message GomokuGameOverPush
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            GomokuGameOverPush.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.arrays || options.defaults)
                    object.winning_line = [];
                if (options.defaults) {
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.room_id = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.room_id = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                    object.reason = options.enums === String ? "GOMOKU_END_NONE" : 0;
                    object.winner_color = options.enums === String ? "GOMOKU_COLOR_NONE" : 0;
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.winner_player_id = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.winner_player_id = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                    object.my_score_delta = 0;
                    object.my_new_score = 0;
                    if ($util.Long) {
                        let long = new $util.Long(0, 0, false);
                        object.my_beans = options.longs === String ? long.toString() : options.longs === Number ? long.toNumber() : typeof BigInt !== "undefined" && options.longs === BigInt ? long.toBigInt() : long;
                    } else
                        object.my_beans = options.longs === String ? "0" : typeof BigInt !== "undefined" && options.longs === BigInt ? BigInt("0") : 0;
                }
                if (message.room_id != null && Object.hasOwnProperty.call(message, "room_id"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.room_id = typeof message.room_id === "number" ? BigInt(message.room_id) : $util.Long.fromBits(message.room_id.low >>> 0, message.room_id.high >>> 0, false).toBigInt();
                    else if (typeof message.room_id === "number")
                        object.room_id = options.longs === String ? String(message.room_id) : message.room_id;
                    else
                        object.room_id = options.longs === String ? $util.Long.prototype.toString.call(message.room_id) : options.longs === Number ? new $util.LongBits(message.room_id.low >>> 0, message.room_id.high >>> 0).toNumber() : message.room_id;
                if (message.reason != null && Object.hasOwnProperty.call(message, "reason"))
                    object.reason = options.enums === String ? $root.simplegoactor.client.GomokuEndReason[message.reason] === undefined ? message.reason : $root.simplegoactor.client.GomokuEndReason[message.reason] : message.reason;
                if (message.winner_color != null && Object.hasOwnProperty.call(message, "winner_color"))
                    object.winner_color = options.enums === String ? $root.simplegoactor.client.GomokuColor[message.winner_color] === undefined ? message.winner_color : $root.simplegoactor.client.GomokuColor[message.winner_color] : message.winner_color;
                if (message.winner_player_id != null && Object.hasOwnProperty.call(message, "winner_player_id"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.winner_player_id = typeof message.winner_player_id === "number" ? BigInt(message.winner_player_id) : $util.Long.fromBits(message.winner_player_id.low >>> 0, message.winner_player_id.high >>> 0, false).toBigInt();
                    else if (typeof message.winner_player_id === "number")
                        object.winner_player_id = options.longs === String ? String(message.winner_player_id) : message.winner_player_id;
                    else
                        object.winner_player_id = options.longs === String ? $util.Long.prototype.toString.call(message.winner_player_id) : options.longs === Number ? new $util.LongBits(message.winner_player_id.low >>> 0, message.winner_player_id.high >>> 0).toNumber() : message.winner_player_id;
                if (message.winning_line && message.winning_line.length) {
                    object.winning_line = [];
                    for (let j = 0; j < message.winning_line.length; ++j)
                        object.winning_line[j] = $root.simplegoactor.client.GomokuMovePoint.toObject(message.winning_line[j], options, q + 1);
                }
                if (message.my_score_delta != null && Object.hasOwnProperty.call(message, "my_score_delta"))
                    object.my_score_delta = message.my_score_delta;
                if (message.my_new_score != null && Object.hasOwnProperty.call(message, "my_new_score"))
                    object.my_new_score = message.my_new_score;
                if (message.my_beans != null && Object.hasOwnProperty.call(message, "my_beans"))
                    if (typeof BigInt !== "undefined" && options.longs === BigInt)
                        object.my_beans = typeof message.my_beans === "number" ? BigInt(message.my_beans) : $util.Long.fromBits(message.my_beans.low >>> 0, message.my_beans.high >>> 0, false).toBigInt();
                    else if (typeof message.my_beans === "number")
                        object.my_beans = options.longs === String ? String(message.my_beans) : message.my_beans;
                    else
                        object.my_beans = options.longs === String ? $util.Long.prototype.toString.call(message.my_beans) : options.longs === Number ? new $util.LongBits(message.my_beans.low >>> 0, message.my_beans.high >>> 0).toNumber() : message.my_beans;
                return object;
            };

            /**
             * Converts this GomokuGameOverPush to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.GomokuGameOverPush
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            GomokuGameOverPush.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for GomokuGameOverPush
             * @function getTypeUrl
             * @memberof simplegoactor.client.GomokuGameOverPush
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            GomokuGameOverPush.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.GomokuGameOverPush";
            };

            return GomokuGameOverPush;
        })();

        /**
         * GomokuColor enum.
         * @name simplegoactor.client.GomokuColor
         * @enum {number}
         * @property {number} GOMOKU_COLOR_NONE=0 GOMOKU_COLOR_NONE value
         * @property {number} GOMOKU_COLOR_BLACK=1 GOMOKU_COLOR_BLACK value
         * @property {number} GOMOKU_COLOR_WHITE=2 GOMOKU_COLOR_WHITE value
         */
        client.GomokuColor = (function() {
            const valuesById = {}, values = Object.create(valuesById);
            values[valuesById[0] = "GOMOKU_COLOR_NONE"] = 0;
            values[valuesById[1] = "GOMOKU_COLOR_BLACK"] = 1;
            values[valuesById[2] = "GOMOKU_COLOR_WHITE"] = 2;
            return values;
        })();

        /**
         * GomokuEndReason enum.
         * @name simplegoactor.client.GomokuEndReason
         * @enum {number}
         * @property {number} GOMOKU_END_NONE=0 GOMOKU_END_NONE value
         * @property {number} GOMOKU_END_FIVE_IN_ROW=1 GOMOKU_END_FIVE_IN_ROW value
         * @property {number} GOMOKU_END_RESIGN=2 GOMOKU_END_RESIGN value
         * @property {number} GOMOKU_END_DRAW_AGREED=3 GOMOKU_END_DRAW_AGREED value
         * @property {number} GOMOKU_END_BOARD_FULL=4 GOMOKU_END_BOARD_FULL value
         */
        client.GomokuEndReason = (function() {
            const valuesById = {}, values = Object.create(valuesById);
            values[valuesById[0] = "GOMOKU_END_NONE"] = 0;
            values[valuesById[1] = "GOMOKU_END_FIVE_IN_ROW"] = 1;
            values[valuesById[2] = "GOMOKU_END_RESIGN"] = 2;
            values[valuesById[3] = "GOMOKU_END_DRAW_AGREED"] = 3;
            values[valuesById[4] = "GOMOKU_END_BOARD_FULL"] = 4;
            return values;
        })();

        client.GomokuMovePoint = (function() {

            /**
             * Properties of a GomokuMovePoint.
             * @memberof simplegoactor.client
             * @interface IGomokuMovePoint
             * @property {number|null} [row] GomokuMovePoint row
             * @property {number|null} [col] GomokuMovePoint col
             * @property {simplegoactor.client.GomokuColor|null} [color] GomokuMovePoint color
             */

            /**
             * Constructs a new GomokuMovePoint.
             * @memberof simplegoactor.client
             * @classdesc Represents a GomokuMovePoint.
             * @implements IGomokuMovePoint
             * @constructor
             * @param {simplegoactor.client.IGomokuMovePoint=} [properties] Properties to set
             */
            function GomokuMovePoint(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * GomokuMovePoint row.
             * @member {number} row
             * @memberof simplegoactor.client.GomokuMovePoint
             * @instance
             */
            GomokuMovePoint.prototype.row = 0;

            /**
             * GomokuMovePoint col.
             * @member {number} col
             * @memberof simplegoactor.client.GomokuMovePoint
             * @instance
             */
            GomokuMovePoint.prototype.col = 0;

            /**
             * GomokuMovePoint color.
             * @member {simplegoactor.client.GomokuColor} color
             * @memberof simplegoactor.client.GomokuMovePoint
             * @instance
             */
            GomokuMovePoint.prototype.color = 0;

            /**
             * Creates a new GomokuMovePoint instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.GomokuMovePoint
             * @static
             * @param {simplegoactor.client.IGomokuMovePoint=} [properties] Properties to set
             * @returns {simplegoactor.client.GomokuMovePoint} GomokuMovePoint instance
             */
            GomokuMovePoint.create = function create(properties) {
                return new GomokuMovePoint(properties);
            };

            /**
             * Encodes the specified GomokuMovePoint message. Does not implicitly {@link simplegoactor.client.GomokuMovePoint.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.GomokuMovePoint
             * @static
             * @param {simplegoactor.client.IGomokuMovePoint} message GomokuMovePoint message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuMovePoint.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.row != null && Object.hasOwnProperty.call(message, "row"))
                    writer.uint32(/* id 1, wireType 0 =*/8).int32(message.row);
                if (message.col != null && Object.hasOwnProperty.call(message, "col"))
                    writer.uint32(/* id 2, wireType 0 =*/16).int32(message.col);
                if (message.color != null && Object.hasOwnProperty.call(message, "color"))
                    writer.uint32(/* id 3, wireType 0 =*/24).int32(message.color);
                return writer;
            };

            /**
             * Encodes the specified GomokuMovePoint message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuMovePoint.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.GomokuMovePoint
             * @static
             * @param {simplegoactor.client.IGomokuMovePoint} message GomokuMovePoint message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuMovePoint.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a GomokuMovePoint message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.GomokuMovePoint
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.GomokuMovePoint} GomokuMovePoint
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuMovePoint.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.GomokuMovePoint();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.row = reader.int32();
                            break;
                        }
                    case 2: {
                            message.col = reader.int32();
                            break;
                        }
                    case 3: {
                            message.color = reader.int32();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a GomokuMovePoint message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.GomokuMovePoint
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.GomokuMovePoint} GomokuMovePoint
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuMovePoint.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a GomokuMovePoint message.
             * @function verify
             * @memberof simplegoactor.client.GomokuMovePoint
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            GomokuMovePoint.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.row != null && Object.hasOwnProperty.call(message, "row"))
                    if (!$util.isInteger(message.row))
                        return "row: integer expected";
                if (message.col != null && Object.hasOwnProperty.call(message, "col"))
                    if (!$util.isInteger(message.col))
                        return "col: integer expected";
                if (message.color != null && Object.hasOwnProperty.call(message, "color"))
                    switch (message.color) {
                    default:
                        return "color: enum value expected";
                    case 0:
                    case 1:
                    case 2:
                        break;
                    }
                return null;
            };

            /**
             * Creates a GomokuMovePoint message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.GomokuMovePoint
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.GomokuMovePoint} GomokuMovePoint
             */
            GomokuMovePoint.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.GomokuMovePoint)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.GomokuMovePoint: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.GomokuMovePoint();
                if (object.row != null)
                    message.row = object.row | 0;
                if (object.col != null)
                    message.col = object.col | 0;
                switch (object.color) {
                default:
                    if (typeof object.color === "number") {
                        message.color = object.color;
                        break;
                    }
                    break;
                case "GOMOKU_COLOR_NONE":
                case 0:
                    message.color = 0;
                    break;
                case "GOMOKU_COLOR_BLACK":
                case 1:
                    message.color = 1;
                    break;
                case "GOMOKU_COLOR_WHITE":
                case 2:
                    message.color = 2;
                    break;
                }
                return message;
            };

            /**
             * Creates a plain object from a GomokuMovePoint message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.GomokuMovePoint
             * @static
             * @param {simplegoactor.client.GomokuMovePoint} message GomokuMovePoint
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            GomokuMovePoint.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults) {
                    object.row = 0;
                    object.col = 0;
                    object.color = options.enums === String ? "GOMOKU_COLOR_NONE" : 0;
                }
                if (message.row != null && Object.hasOwnProperty.call(message, "row"))
                    object.row = message.row;
                if (message.col != null && Object.hasOwnProperty.call(message, "col"))
                    object.col = message.col;
                if (message.color != null && Object.hasOwnProperty.call(message, "color"))
                    object.color = options.enums === String ? $root.simplegoactor.client.GomokuColor[message.color] === undefined ? message.color : $root.simplegoactor.client.GomokuColor[message.color] : message.color;
                return object;
            };

            /**
             * Converts this GomokuMovePoint to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.GomokuMovePoint
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            GomokuMovePoint.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for GomokuMovePoint
             * @function getTypeUrl
             * @memberof simplegoactor.client.GomokuMovePoint
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            GomokuMovePoint.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.GomokuMovePoint";
            };

            return GomokuMovePoint;
        })();

        client.GomokuRoomPlayer = (function() {

            /**
             * Properties of a GomokuRoomPlayer.
             * @memberof simplegoactor.client
             * @interface IGomokuRoomPlayer
             * @property {simplegoactor.client.IPlayerBrief|null} [brief] GomokuRoomPlayer brief
             * @property {simplegoactor.client.GomokuColor|null} [color] GomokuRoomPlayer color
             * @property {boolean|null} [online] GomokuRoomPlayer online
             */

            /**
             * Constructs a new GomokuRoomPlayer.
             * @memberof simplegoactor.client
             * @classdesc Represents a GomokuRoomPlayer.
             * @implements IGomokuRoomPlayer
             * @constructor
             * @param {simplegoactor.client.IGomokuRoomPlayer=} [properties] Properties to set
             */
            function GomokuRoomPlayer(properties) {
                if (properties)
                    for (let keys = Object.keys(properties), i = 0; i < keys.length; ++i)
                        if (properties[keys[i]] != null && keys[i] !== "__proto__")
                            this[keys[i]] = properties[keys[i]];
            }

            /**
             * GomokuRoomPlayer brief.
             * @member {simplegoactor.client.IPlayerBrief|null|undefined} brief
             * @memberof simplegoactor.client.GomokuRoomPlayer
             * @instance
             */
            GomokuRoomPlayer.prototype.brief = null;

            /**
             * GomokuRoomPlayer color.
             * @member {simplegoactor.client.GomokuColor} color
             * @memberof simplegoactor.client.GomokuRoomPlayer
             * @instance
             */
            GomokuRoomPlayer.prototype.color = 0;

            /**
             * GomokuRoomPlayer online.
             * @member {boolean} online
             * @memberof simplegoactor.client.GomokuRoomPlayer
             * @instance
             */
            GomokuRoomPlayer.prototype.online = false;

            /**
             * Creates a new GomokuRoomPlayer instance using the specified properties.
             * @function create
             * @memberof simplegoactor.client.GomokuRoomPlayer
             * @static
             * @param {simplegoactor.client.IGomokuRoomPlayer=} [properties] Properties to set
             * @returns {simplegoactor.client.GomokuRoomPlayer} GomokuRoomPlayer instance
             */
            GomokuRoomPlayer.create = function create(properties) {
                return new GomokuRoomPlayer(properties);
            };

            /**
             * Encodes the specified GomokuRoomPlayer message. Does not implicitly {@link simplegoactor.client.GomokuRoomPlayer.verify|verify} messages.
             * @function encode
             * @memberof simplegoactor.client.GomokuRoomPlayer
             * @static
             * @param {simplegoactor.client.IGomokuRoomPlayer} message GomokuRoomPlayer message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuRoomPlayer.encode = function encode(message, writer, q) {
                if (!writer)
                    writer = $Writer.create();
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                if (message.brief != null && Object.hasOwnProperty.call(message, "brief"))
                    $root.simplegoactor.client.PlayerBrief.encode(message.brief, writer.uint32(/* id 1, wireType 2 =*/10).fork(), q + 1).ldelim();
                if (message.color != null && Object.hasOwnProperty.call(message, "color"))
                    writer.uint32(/* id 2, wireType 0 =*/16).int32(message.color);
                if (message.online != null && Object.hasOwnProperty.call(message, "online"))
                    writer.uint32(/* id 3, wireType 0 =*/24).bool(message.online);
                return writer;
            };

            /**
             * Encodes the specified GomokuRoomPlayer message, length delimited. Does not implicitly {@link simplegoactor.client.GomokuRoomPlayer.verify|verify} messages.
             * @function encodeDelimited
             * @memberof simplegoactor.client.GomokuRoomPlayer
             * @static
             * @param {simplegoactor.client.IGomokuRoomPlayer} message GomokuRoomPlayer message or plain object to encode
             * @param {$protobuf.Writer} [writer] Writer to encode to
             * @returns {$protobuf.Writer} Writer
             */
            GomokuRoomPlayer.encodeDelimited = function encodeDelimited(message, writer) {
                return this.encode(message, writer && writer.len ? writer.fork() : writer).ldelim();
            };

            /**
             * Decodes a GomokuRoomPlayer message from the specified reader or buffer.
             * @function decode
             * @memberof simplegoactor.client.GomokuRoomPlayer
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @param {number} [length] Message length if known beforehand
             * @returns {simplegoactor.client.GomokuRoomPlayer} GomokuRoomPlayer
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuRoomPlayer.decode = function decode(reader, length, error, long) {
                if (!(reader instanceof $Reader))
                    reader = $Reader.create(reader);
                if (long === undefined)
                    long = 0;
                if (long > $Reader.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let end, message;
                if (length === undefined)
                    end = reader.len;
                else {
                    end = reader.pos + length;
                    if (end > reader.len)
                        throw RangeError("index out of range");
                    length = reader.len;
                    reader.len = end;
                }
                message = new $root.simplegoactor.client.GomokuRoomPlayer();
                while (reader.pos < end) {
                    let tag = reader.uint32();
                    if (tag === error)
                        break;
                    switch (tag >>> 3) {
                    case 1: {
                            message.brief = $root.simplegoactor.client.PlayerBrief.decode(reader, reader.uint32(), undefined, long + 1);
                            break;
                        }
                    case 2: {
                            message.color = reader.int32();
                            break;
                        }
                    case 3: {
                            message.online = reader.bool();
                            break;
                        }
                    default:
                        reader.skipType(tag & 7, long);
                        break;
                    }
                }
                if (length !== undefined) {
                    if (reader.pos !== end)
                        throw RangeError("index out of range");
                    reader.len = length;
                }
                return message;
            };

            /**
             * Decodes a GomokuRoomPlayer message from the specified reader or buffer, length delimited.
             * @function decodeDelimited
             * @memberof simplegoactor.client.GomokuRoomPlayer
             * @static
             * @param {$protobuf.Reader|Uint8Array} reader Reader or buffer to decode from
             * @returns {simplegoactor.client.GomokuRoomPlayer} GomokuRoomPlayer
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            GomokuRoomPlayer.decodeDelimited = function decodeDelimited(reader) {
                if (!(reader instanceof $Reader))
                    reader = new $Reader(reader);
                return this.decode(reader, reader.uint32());
            };

            /**
             * Verifies a GomokuRoomPlayer message.
             * @function verify
             * @memberof simplegoactor.client.GomokuRoomPlayer
             * @static
             * @param {Object.<string,*>} message Plain object to verify
             * @returns {string|null} `null` if valid, otherwise the reason why it is not
             */
            GomokuRoomPlayer.verify = function verify(message, long) {
                if (typeof message !== "object" || message === null)
                    return "object expected";
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    return "maximum nesting depth exceeded";
                if (message.brief != null && Object.hasOwnProperty.call(message, "brief")) {
                    let error = $root.simplegoactor.client.PlayerBrief.verify(message.brief, long + 1);
                    if (error)
                        return "brief." + error;
                }
                if (message.color != null && Object.hasOwnProperty.call(message, "color"))
                    switch (message.color) {
                    default:
                        return "color: enum value expected";
                    case 0:
                    case 1:
                    case 2:
                        break;
                    }
                if (message.online != null && Object.hasOwnProperty.call(message, "online"))
                    if (typeof message.online !== "boolean")
                        return "online: boolean expected";
                return null;
            };

            /**
             * Creates a GomokuRoomPlayer message from a plain object. Also converts values to their respective internal types.
             * @function fromObject
             * @memberof simplegoactor.client.GomokuRoomPlayer
             * @static
             * @param {Object.<string,*>} object Plain object
             * @returns {simplegoactor.client.GomokuRoomPlayer} GomokuRoomPlayer
             */
            GomokuRoomPlayer.fromObject = function fromObject(object, long) {
                if (object instanceof $root.simplegoactor.client.GomokuRoomPlayer)
                    return object;
                if (!$util.isObject(object))
                    throw TypeError(".simplegoactor.client.GomokuRoomPlayer: object expected");
                if (long === undefined)
                    long = 0;
                if (long > $util.recursionLimit)
                    throw Error("maximum nesting depth exceeded");
                let message = new $root.simplegoactor.client.GomokuRoomPlayer();
                if (object.brief != null) {
                    if (!$util.isObject(object.brief))
                        throw TypeError(".simplegoactor.client.GomokuRoomPlayer.brief: object expected");
                    message.brief = $root.simplegoactor.client.PlayerBrief.fromObject(object.brief, long + 1);
                }
                switch (object.color) {
                default:
                    if (typeof object.color === "number") {
                        message.color = object.color;
                        break;
                    }
                    break;
                case "GOMOKU_COLOR_NONE":
                case 0:
                    message.color = 0;
                    break;
                case "GOMOKU_COLOR_BLACK":
                case 1:
                    message.color = 1;
                    break;
                case "GOMOKU_COLOR_WHITE":
                case 2:
                    message.color = 2;
                    break;
                }
                if (object.online != null)
                    message.online = Boolean(object.online);
                return message;
            };

            /**
             * Creates a plain object from a GomokuRoomPlayer message. Also converts values to other types if specified.
             * @function toObject
             * @memberof simplegoactor.client.GomokuRoomPlayer
             * @static
             * @param {simplegoactor.client.GomokuRoomPlayer} message GomokuRoomPlayer
             * @param {$protobuf.IConversionOptions} [options] Conversion options
             * @returns {Object.<string,*>} Plain object
             */
            GomokuRoomPlayer.toObject = function toObject(message, options, q) {
                if (!options)
                    options = {};
                if (q === undefined)
                    q = 0;
                if (q > $util.recursionLimit)
                    throw Error("max depth exceeded");
                let object = {};
                if (options.defaults) {
                    object.brief = null;
                    object.color = options.enums === String ? "GOMOKU_COLOR_NONE" : 0;
                    object.online = false;
                }
                if (message.brief != null && Object.hasOwnProperty.call(message, "brief"))
                    object.brief = $root.simplegoactor.client.PlayerBrief.toObject(message.brief, options, q + 1);
                if (message.color != null && Object.hasOwnProperty.call(message, "color"))
                    object.color = options.enums === String ? $root.simplegoactor.client.GomokuColor[message.color] === undefined ? message.color : $root.simplegoactor.client.GomokuColor[message.color] : message.color;
                if (message.online != null && Object.hasOwnProperty.call(message, "online"))
                    object.online = message.online;
                return object;
            };

            /**
             * Converts this GomokuRoomPlayer to JSON.
             * @function toJSON
             * @memberof simplegoactor.client.GomokuRoomPlayer
             * @instance
             * @returns {Object.<string,*>} JSON object
             */
            GomokuRoomPlayer.prototype.toJSON = function toJSON() {
                return this.constructor.toObject(this, $protobuf.util.toJSONOptions);
            };

            /**
             * Gets the default type url for GomokuRoomPlayer
             * @function getTypeUrl
             * @memberof simplegoactor.client.GomokuRoomPlayer
             * @static
             * @param {string} [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns {string} The default type url
             */
            GomokuRoomPlayer.getTypeUrl = function getTypeUrl(typeUrlPrefix) {
                if (typeUrlPrefix === undefined) {
                    typeUrlPrefix = "type.googleapis.com";
                }
                return typeUrlPrefix + "/simplegoactor.client.GomokuRoomPlayer";
            };

            return GomokuRoomPlayer;
        })();

        return client;
    })();

    return simplegoactor;
})();

export { $root as default };
