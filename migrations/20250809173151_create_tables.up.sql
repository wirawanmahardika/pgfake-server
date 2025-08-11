CREATE TABLE
  users (
    id CHAR(36)                                                              ,
    email VARCHAR(101) NOT NULL                                              ,
    username VARCHAR(101) NOT NULL                                           ,
    `password` VARCHAR(101)                                                  ,
    api_key VARCHAR(50)                                                      ,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP                            ,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id)                                                         ,
    UNIQUE KEY (username, email)
  );