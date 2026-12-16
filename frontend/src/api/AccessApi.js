import BaseApi from './BaseApi';

class AccessApi extends BaseApi {
  login = (params) => this.http('/login', params, 'POST');

  logout = (params) => this.http('/logout', params, 'POST');

  changeUsername = (params) => this.http('/change-username', params, 'POST');

  changePwd = (params) => this.http('/change-pwd', params, 'POST');
}
export default new AccessApi();
